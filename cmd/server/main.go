package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/yanhuang/yanhuang/internal/cache"
	"github.com/yanhuang/yanhuang/internal/config"
	"github.com/yanhuang/yanhuang/internal/handler"
	"github.com/yanhuang/yanhuang/internal/middleware"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/observability"
	"github.com/yanhuang/yanhuang/internal/realtime"
	"github.com/yanhuang/yanhuang/internal/repository"
	"github.com/yanhuang/yanhuang/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	otelgorm "gorm.io/plugin/opentelemetry/tracing"
)

const legacyDefaultJWTSecret = "your-jwt-secret-key-change-in-production"

func validateJWTSecret(cfg *config.Config) {
	secret := cfg.JWT.Secret
	weak := secret == "" || secret == legacyDefaultJWTSecret || len(secret) < 32
	if !weak {
		return
	}
	if strings.EqualFold(cfg.Server.Mode, gin.ReleaseMode) {
		log.Fatalf("JWT secret is missing, uses the legacy default, or is shorter than 32 characters; set YANHUANG_JWT_SECRET")
	}
	log.Printf("Warning: JWT secret is missing or weak; set YANHUANG_JWT_SECRET to at least 32 characters")
}

func validateSecurityKey(cfg *config.Config) {
	if len(cfg.Security.EncryptionKey) >= 32 {
		return
	}
	if strings.EqualFold(cfg.Server.Mode, gin.ReleaseMode) {
		log.Fatalf("YANHUANG_SECURITY_ENCRYPTION_KEY is required and must be at least 32 characters; set it with openssl rand -base64 32")
	}
	slog.Warn("security_encryption_key_missing_or_weak", "recommendation", "configure YANHUANG_SECURITY_ENCRYPTION_KEY in production")
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	validateJWTSecret(cfg)
	validateSecurityKey(cfg)

	tracingCtx, cancelTracing := context.WithCancel(context.Background())
	defer cancelTracing()
	shutdownTracing, err := observability.InitTracing(tracingCtx, cfg.Observability.OTelEndpoint, cfg.Observability.OTelServiceName, cfg.Observability.SampleRatio)
	if err != nil {
		slog.Warn("otel_tracing_init_failed", "error", err)
	}
	defer func() {
		cancelTracing()
		shutdownTracing()
	}()

	switch cfg.Server.Mode {
	case gin.ReleaseMode, gin.TestMode:
		gin.SetMode(cfg.Server.Mode)
	default:
		gin.SetMode(gin.DebugMode)
	}

	// 连接数据库
	db, err := gorm.Open(postgres.Open(cfg.Database.DSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	if err := db.Use(otelgorm.NewPlugin()); err != nil {
		slog.Warn("gorm_otel_plugin_init_failed", "error", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get database instance: %v", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)
	defer sqlDB.Close()

	// 自动迁移数据库
	if err := model.AutoMigrate(db); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// 初始化Repository
	repo := repository.New(db)

	// 初始化可选Redis缓存（不可用时自动降级为本地模式）
	c, err := cache.New(cfg.Redis)
	if err != nil {
		slog.Warn("redis_unavailable_cache_disabled", "error", err)
		c = cache.NewDisabled()
	}
	defer c.Close()

	// 初始化WebSocket Hub与跨副本事件订阅
	hub := realtime.NewHub(c, cfg.Server.AllowedOrigins)
	defer hub.Close()

	var analyticsDB *sql.DB
	if cfg.Analytics.DatabaseDSN != "" {
		analyticsDB, err = sql.Open("pgx", cfg.Analytics.DatabaseDSN)
		if err != nil {
			slog.Warn("analytics_database_open_failed", "error", err)
			analyticsDB = nil
		} else {
			analyticsDB.SetMaxOpenConns(5)
			analyticsDB.SetMaxIdleConns(1)
			analyticsDB.SetConnMaxLifetime(10 * time.Minute)
			defer analyticsDB.Close()
		}
	}

	// 初始化 Prometheus 指标
	metrics := observability.New()

	// 初始化Service
	svc := service.New(repo, cfg, c, hub, metrics, analyticsDB)

	// 初始化默认管理员用户与RBAC数据
	if err := svc.Auth.InitDefaultAdmin(); err != nil {
		log.Printf("Warning: Failed to init default admin: %v", err)
	}

	// 启动埋点分区维护任务（补建未来分区并清理过期分区）
	maintenanceCtx, cancelMaintenance := context.WithCancel(context.Background())
	defer cancelMaintenance()
	if err := svc.Device.StartMaintenance(maintenanceCtx); err != nil {
		log.Printf("Warning: Failed to start telemetry maintenance: %v", err)
	}
	if err := svc.ExperimentMetric.StartMaintenance(maintenanceCtx); err != nil {
		log.Printf("Warning: Failed to start experiment metric maintenance: %v", err)
	}
	if err := svc.AuditLog.StartMaintenance(maintenanceCtx); err != nil {
		log.Printf("Warning: Failed to start audit log maintenance: %v", err)
	}
	if err := svc.AI.StartMaintenance(maintenanceCtx); err != nil {
		log.Printf("Warning: Failed to start AI maintenance: %v", err)
	}
	if err := svc.Approval.StartTimeoutChecker(maintenanceCtx); err != nil {
		log.Printf("Warning: Failed to start approval timeout checker: %v", err)
	}

	// 初始化Handler
	h := handler.New(svc, hub)

	// 初始化Gin路由
	r := gin.New()
	if err := r.SetTrustedProxies(cfg.Server.TrustedProxies); err != nil {
		log.Fatalf("Failed to set trusted proxies: %v", err)
	}

	// 添加中间件
	r.Use(middleware.RequestID())
	r.Use(otelgin.Middleware(cfg.Observability.OTelServiceName))
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())
	r.Use(middleware.MaxBodySize(int64(cfg.Server.MaxBodySizeMB) << 20))
	r.Use(metrics.Middleware())
	r.Use(middleware.CORS(cfg.Server.AllowedOrigins))
	if cfg.Observability.PrometheusEnabled {
		r.GET("/metrics", observability.Handler())
	}

	// 注册路由
	registerRoutes(r, h, svc, db, c)

	// 启动服务器
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	log.Printf("Server started on :%d", cfg.Server.Port)

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	hub.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}
}

func registerRoutes(r *gin.Engine, h *handler.Handler, svc *service.Service, db *gorm.DB, c *cache.Cache) {
	perm := middleware.RequirePermission
	projectPerm := func(resource, action string) gin.HandlerFunc {
		permission := perm(resource, action)
		projectAccess := middleware.RequireProjectAccess(svc, resource, action)
		return func(c *gin.Context) {
			permission(c)
			if c.IsAborted() {
				return
			}
			projectAccess(c)
		}
	}
	resourcePerm := func(table, param, resource, action string) gin.HandlerFunc {
		permission := perm(resource, action)
		resourceAccess := middleware.RequireProjectAccessID(svc.Access, db, table, param, resource, action)
		return func(c *gin.Context) {
			permission(c)
			if c.IsAborted() {
				return
			}
			resourceAccess(c)
		}
	}

	// 健康检查
	r.GET("/health", func(ctx *gin.Context) {
		checkCtx, cancel := context.WithTimeout(ctx.Request.Context(), 2*time.Second)
		defer cancel()

		status := gin.H{"status": "ok", "database": "ok", "redis": "disabled"}
		healthy := true
		sqlDB, err := db.DB()
		if err != nil || sqlDB.PingContext(checkCtx) != nil {
			status["database"] = "down"
			status["status"] = "unhealthy"
			healthy = false
		}
		if c != nil && c.Enabled() {
			if err := c.Ping(checkCtx); err != nil {
				status["redis"] = "down"
				status["status"] = "unhealthy"
				healthy = false
			} else {
				status["redis"] = "ok"
			}
		}
		if !healthy {
			ctx.JSON(http.StatusServiceUnavailable, status)
			return
		}
		ctx.JSON(http.StatusOK, status)
	})

	// API v1
	v1 := r.Group("/api/v1")
	{
		// 认证相关
		auth := v1.Group("/auth")
		{
			auth.POST("/login", middleware.LoginRateLimit(10, time.Minute), h.Auth.Login)
			auth.POST("/login/totp", middleware.LoginRateLimit(10, time.Minute), h.Auth.VerifyTOTP)
			auth.POST("/register", h.Auth.Register)
		}

		// 需要认证的路由
		authenticated := v1.Group("")
		authenticated.Use(middleware.AuthMiddleware(svc.Auth))
		authenticated.Use(middleware.AuditLog(svc))
		{
			// 当前用户
			authenticated.GET("/me", h.Auth.GetCurrentUser)
			authenticated.POST("/me/2fa/setup", h.Auth.SetupTOTP)
			authenticated.POST("/me/2fa/enable", h.Auth.EnableTOTP)
			authenticated.DELETE("/me/2fa", h.Auth.DisableTOTP)

			// 概览统计（当前登录用户视角）
			authenticated.GET("/dashboard/summary", h.Dashboard.Summary)
			authenticated.GET("/dashboard/activity", h.Dashboard.Activity)
			authenticated.GET("/stats/overview", func(ctx *gin.Context) {
				_, projectTotal, err := svc.Project.List(1, 1)
				if err != nil {
					ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
					return
				}
				var pending int64
				if userID, ok := ctx.Get("userID"); ok {
					if uid, ok := userID.(uuid.UUID); ok {
						_, pending, err = svc.Approval.ListTicketsByApprover(uid, 1, 1)
						if err != nil {
							ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
							return
						}
					}
				}
				running, err := svc.Experiment.CountRunning()
				if err != nil {
					ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
					return
				}
				ctx.JSON(http.StatusOK, gin.H{
					"code": 0,
					"data": gin.H{
						"projects":            projectTotal,
						"pending_approvals":   pending,
						"running_experiments": running,
					},
				})
			})

			// 审计日志
			auditLogs := authenticated.Group("/audit-logs")
			{
				auditLogs.GET("", perm("audit_log", "read"), h.AuditLog.List)
				auditLogs.GET("/search", perm("audit_log", "read"), h.AuditLog.Search)
				auditLogs.GET("/export", perm("audit_log", "read"), h.AuditLog.Export)
				auditLogs.GET("/retention-policy", perm("audit_log", "read"), h.AuditLog.RetentionPolicy)
				auditLogs.GET("/:id", perm("audit_log", "read"), h.AuditLog.GetByID)
			}

			// 项目管理
			projects := authenticated.Group("/projects")
			{
				projects.POST("", perm("project", "create"), h.Project.Create)
				projects.GET("", perm("project", "read"), h.Project.List)
				projects.GET("/:project_id", projectPerm("project", "read"), h.Project.GetByID)
				projects.PUT("/:project_id", projectPerm("project", "update"), h.Project.Update)
				projects.DELETE("/:project_id", projectPerm("project", "delete"), h.Project.Delete)

				// 配置组合
				projects.GET("/:project_id/config-groups", projectPerm("config_group", "read"), h.ConfigGroup.ListByProject)
				projects.POST("/:project_id/config-groups", projectPerm("config_group", "create"), h.ConfigGroup.Create)

				// 配置项
				projects.GET("/:project_id/config-items", projectPerm("config_item", "read"), h.ConfigItem.ListByProject)
				projects.POST("/:project_id/config-items", projectPerm("config_item", "create"), h.ConfigItem.Create)

				// 放量策略
				projects.GET("/:project_id/release-strategies", projectPerm("release_strategy", "read"), h.ReleaseStrategy.ListByProject)
				projects.POST("/:project_id/release-strategies", projectPerm("release_strategy", "create"), h.ReleaseStrategy.Create)

				// 实验
				projects.GET("/:project_id/experiments", projectPerm("experiment", "read"), h.Experiment.ListByProject)
				projects.POST("/:project_id/experiments", projectPerm("experiment", "create"), h.Experiment.Create)

				// 应用
				projects.GET("/:project_id/apps", projectPerm("app", "read"), h.App.ListByProject)

				// 审批单
				projects.GET("/:project_id/approvals", projectPerm("approval", "read"), h.Approval.ListTicketsByProject)

				// 环境管理
				projects.POST("/:project_id/environments", projectPerm("environment", "create"), h.Environment.Create)
				projects.GET("/:project_id/environments", projectPerm("environment", "read"), h.Environment.List)
				projects.POST("/:project_id/environments/sync/preview", projectPerm("environment", "read"), h.Environment.PreviewSync)
				projects.POST("/:project_id/environments/sync", projectPerm("environment", "sync"), h.Environment.Sync)
				projects.GET("/:project_id/environments/sync-records", projectPerm("environment", "read"), h.Environment.ListSyncRecords)

				// IP 地址组
				projects.POST("/:project_id/ip-groups", projectPerm("ip_group", "create"), h.IPGroup.Create)
				projects.GET("/:project_id/ip-groups", projectPerm("ip_group", "read"), h.IPGroup.List)

				// 审批规则与通知渠道
				projects.POST("/:project_id/approval-rules", projectPerm("approval_rule", "create"), h.ApprovalRule.Create)
				projects.GET("/:project_id/approval-rules", projectPerm("approval_rule", "read"), h.ApprovalRule.List)
				projects.POST("/:project_id/approval-templates/:template_id/install", projectPerm("approval_rule", "create"), h.ApprovalTemplate.Install)
				projects.POST("/:project_id/notification-channels", projectPerm("notification", "create"), h.Notification.Create)
				projects.GET("/:project_id/notification-channels", projectPerm("notification", "read"), h.Notification.List)
			}

			// 配置组合详情
			configGroups := authenticated.Group("/config-groups")
			{
				configGroups.GET("/:group_id", resourcePerm("config_groups", "group_id", "config_group", "read"), h.ConfigGroup.GetByID)
				configGroups.PUT("/:group_id", resourcePerm("config_groups", "group_id", "config_group", "update"), h.ConfigGroup.Update)
				configGroups.DELETE("/:group_id", resourcePerm("config_groups", "group_id", "config_group", "delete"), h.ConfigGroup.Delete)

				// 配置项
				configGroups.GET("/:group_id/config-items", resourcePerm("config_groups", "group_id", "config_item", "read"), h.ConfigItem.ListByGroup)
				configGroups.POST("/:group_id/config-items", resourcePerm("config_groups", "group_id", "config_item", "create"), h.ConfigItem.Create)
			}

			// 配置项详情
			configItems := authenticated.Group("/config-items")
			{
				configItems.GET("/:id", resourcePerm("config_items", "id", "config_item", "read"), h.ConfigItem.GetByID)
				configItems.PUT("/:id", resourcePerm("config_items", "id", "config_item", "update"), h.ConfigItem.Update)
				configItems.DELETE("/:id", resourcePerm("config_items", "id", "config_item", "delete"), h.ConfigItem.Delete)
				configItems.GET("/:id/versions", resourcePerm("config_items", "id", "config_item", "read"), h.ConfigItem.GetVersions)
				configItems.POST("/:id/rollback", resourcePerm("config_items", "id", "config_item", "rollback"), h.ConfigItem.Rollback)
				configItems.POST("/:id/publish", resourcePerm("config_items", "id", "config_item", "publish"), h.ConfigItem.Publish)
				configItems.POST("/:id/archive", resourcePerm("config_items", "id", "config_item", "archive"), h.ConfigItem.Archive)
			}

			// 放量策略详情
			releaseStrategies := authenticated.Group("/release-strategies")
			{
				releaseStrategies.GET("/:id", resourcePerm("release_strategies", "id", "release_strategy", "read"), h.ReleaseStrategy.GetByID)
				releaseStrategies.PUT("/:id", resourcePerm("release_strategies", "id", "release_strategy", "update"), h.ReleaseStrategy.Update)
				releaseStrategies.DELETE("/:id", resourcePerm("release_strategies", "id", "release_strategy", "delete"), h.ReleaseStrategy.Delete)
			}

			// 实验详情
			experiments := authenticated.Group("/experiments")
			{
				experiments.GET("/:id", resourcePerm("experiments", "id", "experiment", "read"), h.Experiment.GetByID)
				experiments.PUT("/:id", resourcePerm("experiments", "id", "experiment", "manage"), h.Experiment.Update)
				experiments.DELETE("/:id", resourcePerm("experiments", "id", "experiment", "manage"), h.Experiment.Delete)
				experiments.POST("/:id/start", resourcePerm("experiments", "id", "experiment", "manage"), h.Experiment.Start)
				experiments.POST("/:id/pause", resourcePerm("experiments", "id", "experiment", "manage"), h.Experiment.Pause)
				experiments.POST("/:id/resume", resourcePerm("experiments", "id", "experiment", "manage"), h.Experiment.Resume)
				experiments.POST("/:id/terminate", resourcePerm("experiments", "id", "experiment", "manage"), h.Experiment.Terminate)
				experiments.POST("/:id/conclude", resourcePerm("experiments", "id", "experiment", "manage"), h.Experiment.Conclude)
				experiments.GET("/:id/metrics/dashboard", resourcePerm("experiments", "id", "experiment", "read"), h.ExperimentMetric.Dashboard)
			}

			// 审批单详情
			approvals := authenticated.Group("/approvals")
			{
				approvals.POST("", perm("approval", "create"), h.Approval.CreateTicket)
				approvals.GET("/my", h.Approval.ListMyTickets)
				approvals.GET("/pending", perm("approval", "read"), h.Approval.ListPendingTickets)
				approvals.GET("/:id", resourcePerm("approval_tickets", "id", "approval", "read"), h.Approval.GetTicketByID)
				approvals.GET("/:id/field-diff", resourcePerm("approval_tickets", "id", "approval", "read"), h.Approval.FieldDiff)
				approvals.POST("/:id/approve", resourcePerm("approval_tickets", "id", "approval", "approve"), h.Approval.Approve)
				approvals.POST("/:id/reject", resourcePerm("approval_tickets", "id", "approval", "reject"), h.Approval.Reject)
				approvals.POST("/:id/comment", resourcePerm("approval_tickets", "id", "approval", "read"), h.Approval.Comment)
				approvals.POST("/:id/cancel", resourcePerm("approval_tickets", "id", "approval", "read"), h.Approval.Cancel)
			}

			// 用户管理
			users := authenticated.Group("/users")
			{
				users.GET("", perm("user", "manage"), h.User.List)
				users.POST("", perm("user", "manage"), h.User.Create)
				users.GET("/:id", perm("user", "manage"), h.User.GetByID)
				users.PUT("/:id", perm("user", "manage"), h.User.Update)
				users.DELETE("/:id", perm("user", "manage"), h.User.Delete)
				users.POST("/:id/change-password", h.User.ChangePassword)
				users.POST("/:id/reset-password", perm("user", "manage"), h.User.ResetPassword)
				users.POST("/:id/roles", perm("user", "manage"), h.User.AddRole)
				users.PUT("/:id/roles", perm("user", "manage"), h.Role.AssignUserRoles)
				users.DELETE("/:id/roles/:role_id", perm("user", "manage"), h.User.RemoveRole)
			}

			// SQL 分析查询
			analytics := authenticated.Group("/analytics")
			{
				analytics.POST("/sql/query", perm("analytics", "read"), h.Analytics.Query)
				analytics.POST("/funnels", perm("analytics", "read"), h.Analytics.Funnel)
				analytics.POST("/retention", perm("analytics", "read"), h.Analytics.Retention)
				analytics.POST("/event-properties", perm("analytics", "read"), h.Analytics.EventProperties)
				analytics.POST("/exports", perm("analytics", "read"), h.Analytics.Export)
			}

			// AI 助手、模型配置与成本配额
			authenticated.GET("/ai/status", h.AI.Status)
			ai := authenticated.Group("/ai")
			{
				ai.POST("/nl2sql/generate", perm("ai", "use"), h.AI.GenerateNL2SQL)
				ai.POST("/nl2sql/execute", perm("ai", "use"), h.AI.ExecuteNL2SQL)
				ai.POST("/experiments/:id/insight", perm("ai", "use"), h.AI.ExperimentInsight)
				ai.POST("/approvals/:id/summary", perm("ai", "use"), h.AI.ApprovalSummary)
				ai.POST("/config/proposal", perm("ai", "use"), h.AI.ConfigProposal)
				ai.POST("/agent/chat/stream", perm("ai", "use"), h.AI.AgentChatStream)
				ai.GET("/usage", perm("ai_model", "read"), h.AI.Usage)
				ai.GET("/quotas", perm("ai_model", "read"), h.AI.ListQuotas)
				ai.PUT("/quotas", perm("ai_model", "manage"), h.AI.SetQuota)
				ai.POST("/golden-eval", perm("ai_model", "manage"), h.AI.EvaluateGolden)
				ai.GET("/inspection/alerts", perm("ai", "use"), h.AI.ListAlerts)
				ai.POST("/inspection/run", perm("ai_model", "manage"), h.AI.RunInspection)
			}
			aiModels := authenticated.Group("/ai-models")
			{
				aiModels.GET("", perm("ai_model", "read"), h.AI.ListModels)
				aiModels.POST("", perm("ai_model", "manage"), h.AI.CreateModel)
				aiModels.PUT("/:id", perm("ai_model", "manage"), h.AI.UpdateModel)
				aiModels.DELETE("/:id", perm("ai_model", "manage"), h.AI.DeleteModel)
				aiModels.POST("/:id/test", perm("ai_model", "manage"), h.AI.TestModel)
			}

			// 角色与细粒度权限
			permissions := authenticated.Group("/permissions")
			{
				permissions.GET("", perm("role", "read"), h.Role.ListPermissions)
			}
			roles := authenticated.Group("/roles")
			{
				roles.GET("", perm("role", "read"), h.Role.ListRoles)
				roles.POST("", perm("role", "create"), h.Role.CreateRole)
				roles.PUT("/:id", perm("role", "update"), h.Role.UpdateRole)
				roles.DELETE("/:id", perm("role", "delete"), h.Role.DeleteRole)
			}

			// 应用管理
			apps := authenticated.Group("/apps")
			{
				apps.POST("", perm("app", "create"), h.App.Create)
				apps.GET("/:id", resourcePerm("apps", "id", "app", "read"), h.App.GetByID)
				apps.PUT("/:id", resourcePerm("apps", "id", "app", "update"), h.App.Update)
				apps.DELETE("/:id", resourcePerm("apps", "id", "app", "delete"), h.App.Delete)
				apps.POST("/:id/regenerate-key", resourcePerm("apps", "id", "app", "update"), h.App.RegenerateAppKey)
				apps.POST("/:id/status", resourcePerm("apps", "id", "app", "update"), h.App.UpdateStatus)
			}

			// 设备管理与指标
			devices := authenticated.Group("/devices")
			{
				devices.GET("", perm("device", "read"), h.Device.List)
				devices.GET("/stats", perm("device", "read"), h.Device.Stats)
				devices.GET("/dimensions", perm("device", "read"), h.Device.DimensionStats)
				devices.GET("/:id", resourcePerm("devices", "id", "device", "read"), h.Device.GetByID)
				devices.POST("/:id/status", resourcePerm("devices", "id", "device", "update"), h.Device.UpdateStatus)
				devices.POST("/:id/identifier/reset", resourcePerm("devices", "id", "device", "manage"), h.Device.ResetIdentifier)
				devices.POST("/:id/anonymize", resourcePerm("devices", "id", "device", "manage"), h.Device.Anonymize)
				devices.DELETE("/:id", resourcePerm("devices", "id", "device", "delete"), h.Device.Delete)
			}

			deviceEvents := authenticated.Group("/device-events")
			{
				deviceEvents.GET("", perm("device_event", "read"), h.Device.ListEvents)
				deviceEvents.GET("/:id", resourcePerm("device_events", "id", "device_event", "read"), h.Device.GetEvent)
			}

			// 环境详情
			environments := authenticated.Group("/environments")
			{
				environments.GET("/:environment_id", resourcePerm("environments", "environment_id", "environment", "read"), h.Environment.GetByID)
				environments.PUT("/:environment_id", resourcePerm("environments", "environment_id", "environment", "update"), h.Environment.Update)
				environments.DELETE("/:environment_id", resourcePerm("environments", "environment_id", "environment", "delete"), h.Environment.Delete)
				environments.POST("/sync-records/:sync_id/rollback", perm("environment", "sync"), h.Environment.RollbackSync)
			}

			// IP 地址组详情
			ipGroups := authenticated.Group("/ip-groups")
			{
				ipGroups.GET("/:group_id", resourcePerm("ip_groups", "group_id", "ip_group", "read"), h.IPGroup.GetByID)
				ipGroups.PUT("/:group_id", resourcePerm("ip_groups", "group_id", "ip_group", "update"), h.IPGroup.Update)
				ipGroups.DELETE("/:group_id", resourcePerm("ip_groups", "group_id", "ip_group", "delete"), h.IPGroup.Delete)
			}

			// 审批规则详情
			approvalRules := authenticated.Group("/approval-rules")
			{
				approvalRules.GET("/:rule_id", resourcePerm("approval_rules", "rule_id", "approval_rule", "read"), h.ApprovalRule.GetByID)
				approvalRules.PUT("/:rule_id", resourcePerm("approval_rules", "rule_id", "approval_rule", "update"), h.ApprovalRule.Update)
				approvalRules.DELETE("/:rule_id", resourcePerm("approval_rules", "rule_id", "approval_rule", "delete"), h.ApprovalRule.Delete)
			}

			// 审批模板市场
			approvalTemplates := authenticated.Group("/approval-templates")
			{
				approvalTemplates.GET("", perm("approval_rule", "read"), h.ApprovalTemplate.List)
				approvalTemplates.POST("", perm("approval_rule", "create"), h.ApprovalTemplate.Create)
				approvalTemplates.GET("/:template_id", perm("approval_rule", "read"), h.ApprovalTemplate.GetByID)
				approvalTemplates.PUT("/:template_id", perm("approval_rule", "update"), h.ApprovalTemplate.Update)
				approvalTemplates.DELETE("/:template_id", perm("approval_rule", "delete"), h.ApprovalTemplate.Delete)
			}

			// 通知渠道详情
			notificationChannels := authenticated.Group("/notification-channels")
			{
				notificationChannels.GET("/:channel_id", resourcePerm("notification_channels", "channel_id", "notification", "read"), h.Notification.GetByID)
				notificationChannels.PUT("/:channel_id", resourcePerm("notification_channels", "channel_id", "notification", "update"), h.Notification.Update)
				notificationChannels.DELETE("/:channel_id", resourcePerm("notification_channels", "channel_id", "notification", "delete"), h.Notification.Delete)
				notificationChannels.POST("/:channel_id/test", resourcePerm("notification_channels", "channel_id", "notification", "test"), h.Notification.Test)
			}

		}

		// 客户端配置获取（不需要认证，使用App Key）
		configs := v1.Group("/configs")
		{
			configs.GET("/:project_id/:environment", h.Config.GetConfig)
			configs.GET("/:project_id/:environment/:group_code", h.Config.GetGroupConfig)
		}

		// 客户端设备注册与埋点上报（不需要JWT，使用App Key + 包名校验）
		clientDevice := v1.Group("/device")
		{
			clientDevice.POST("/:project_id/:environment/register", h.Device.Register)
			clientDevice.POST("/:project_id/:environment/heartbeat", h.Device.Heartbeat)
			clientDevice.POST("/:project_id/:environment/events", h.Device.ReportEvents)
		}

		// 客户端实验指标上报（不需要JWT，使用App Key + 包名校验）
		clientMetrics := v1.Group("/metrics")
		{
			clientMetrics.POST("/experiments/:experiment_id/reports", h.ExperimentMetric.Report)
		}

		// WebSocket配置变更推送
		ws := v1.Group("/ws")
		{
			ws.GET("/configs/:project_id/:environment", h.WebSocket.HandleWebSocket)
		}
	}
}
