package main

import (
	"context"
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
	"github.com/yanhuang/yanhuang/internal/realtime"
	"github.com/yanhuang/yanhuang/internal/repository"
	"github.com/yanhuang/yanhuang/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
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

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	validateJWTSecret(cfg)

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

	// 初始化Service
	svc := service.New(repo, cfg, c, hub)

	// 初始化默认管理员用户与RBAC数据
	if err := svc.Auth.InitDefaultAdmin(); err != nil {
		log.Printf("Warning: Failed to init default admin: %v", err)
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
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())
	r.Use(middleware.MaxBodySize(4 << 20))
	r.Use(middleware.CORS(cfg.Server.AllowedOrigins))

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
			auth.POST("/register", h.Auth.Register)
		}

		// 需要认证的路由
		authenticated := v1.Group("")
		authenticated.Use(middleware.AuthMiddleware(svc.Auth))
		authenticated.Use(middleware.AuditLog(svc))
		{
			// 当前用户
			authenticated.GET("/me", h.Auth.GetCurrentUser)

			// 概览统计（当前登录用户视角）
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
				auditLogs.GET("/:id", perm("audit_log", "read"), h.AuditLog.GetByID)
			}

			// 项目管理
			projects := authenticated.Group("/projects")
			{
				projects.POST("", perm("project", "create"), h.Project.Create)
				projects.GET("", perm("project", "read"), h.Project.List)
				projects.GET("/:project_id", perm("project", "read"), h.Project.GetByID)
				projects.PUT("/:project_id", perm("project", "update"), h.Project.Update)
				projects.DELETE("/:project_id", perm("project", "delete"), h.Project.Delete)

				// 配置组合
				projects.GET("/:project_id/config-groups", perm("config_group", "read"), h.ConfigGroup.ListByProject)
				projects.POST("/:project_id/config-groups", perm("config_group", "create"), h.ConfigGroup.Create)

				// 配置项
				projects.GET("/:project_id/config-items", perm("config_item", "read"), h.ConfigItem.ListByProject)
				projects.POST("/:project_id/config-items", perm("config_item", "create"), h.ConfigItem.Create)

				// 放量策略
				projects.GET("/:project_id/release-strategies", perm("release_strategy", "read"), h.ReleaseStrategy.ListByProject)
				projects.POST("/:project_id/release-strategies", perm("release_strategy", "create"), h.ReleaseStrategy.Create)

				// 实验
				projects.GET("/:project_id/experiments", perm("experiment", "read"), h.Experiment.ListByProject)
				projects.POST("/:project_id/experiments", perm("experiment", "create"), h.Experiment.Create)

				// 应用
				projects.GET("/:project_id/apps", perm("app", "read"), h.App.ListByProject)

				// 审批单
				projects.GET("/:project_id/approvals", perm("approval", "read"), h.Approval.ListTicketsByProject)
			}

			// 配置组合详情
			configGroups := authenticated.Group("/config-groups")
			{
				configGroups.GET("/:group_id", perm("config_group", "read"), h.ConfigGroup.GetByID)
				configGroups.PUT("/:group_id", perm("config_group", "update"), h.ConfigGroup.Update)
				configGroups.DELETE("/:group_id", perm("config_group", "delete"), h.ConfigGroup.Delete)

				// 配置项
				configGroups.GET("/:group_id/config-items", perm("config_item", "read"), h.ConfigItem.ListByGroup)
				configGroups.POST("/:group_id/config-items", perm("config_item", "create"), h.ConfigItem.Create)
			}

			// 配置项详情
			configItems := authenticated.Group("/config-items")
			{
				configItems.GET("/:id", perm("config_item", "read"), h.ConfigItem.GetByID)
				configItems.PUT("/:id", perm("config_item", "update"), h.ConfigItem.Update)
				configItems.DELETE("/:id", perm("config_item", "delete"), h.ConfigItem.Delete)
				configItems.GET("/:id/versions", perm("config_item", "read"), h.ConfigItem.GetVersions)
				configItems.POST("/:id/rollback", perm("config_item", "rollback"), h.ConfigItem.Rollback)
			}

			// 放量策略详情
			releaseStrategies := authenticated.Group("/release-strategies")
			{
				releaseStrategies.GET("/:id", perm("release_strategy", "read"), h.ReleaseStrategy.GetByID)
				releaseStrategies.PUT("/:id", perm("release_strategy", "update"), h.ReleaseStrategy.Update)
				releaseStrategies.DELETE("/:id", perm("release_strategy", "delete"), h.ReleaseStrategy.Delete)
			}

			// 实验详情
			experiments := authenticated.Group("/experiments")
			{
				experiments.GET("/:id", perm("experiment", "read"), h.Experiment.GetByID)
				experiments.PUT("/:id", perm("experiment", "manage"), h.Experiment.Update)
				experiments.DELETE("/:id", perm("experiment", "manage"), h.Experiment.Delete)
				experiments.POST("/:id/start", perm("experiment", "manage"), h.Experiment.Start)
				experiments.POST("/:id/pause", perm("experiment", "manage"), h.Experiment.Pause)
				experiments.POST("/:id/resume", perm("experiment", "manage"), h.Experiment.Resume)
				experiments.POST("/:id/terminate", perm("experiment", "manage"), h.Experiment.Terminate)
				experiments.POST("/:id/conclude", perm("experiment", "manage"), h.Experiment.Conclude)
			}

			// 审批单详情
			approvals := authenticated.Group("/approvals")
			{
				approvals.POST("", perm("approval", "create"), h.Approval.CreateTicket)
				approvals.GET("/my", h.Approval.ListMyTickets)
				approvals.GET("/pending", perm("approval", "read"), h.Approval.ListPendingTickets)
				approvals.GET("/:id", perm("approval", "read"), h.Approval.GetTicketByID)
				approvals.POST("/:id/approve", perm("approval", "approve"), h.Approval.Approve)
				approvals.POST("/:id/reject", perm("approval", "reject"), h.Approval.Reject)
				approvals.POST("/:id/comment", h.Approval.Comment)
				approvals.POST("/:id/cancel", h.Approval.Cancel)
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
				users.DELETE("/:id/roles/:role_id", perm("user", "manage"), h.User.RemoveRole)
			}

			// 应用管理
			apps := authenticated.Group("/apps")
			{
				apps.POST("", perm("app", "create"), h.App.Create)
				apps.GET("/:id", perm("app", "read"), h.App.GetByID)
				apps.PUT("/:id", perm("app", "update"), h.App.Update)
				apps.DELETE("/:id", perm("app", "delete"), h.App.Delete)
				apps.POST("/:id/regenerate-key", perm("app", "update"), h.App.RegenerateAppKey)
				apps.POST("/:id/status", perm("app", "update"), h.App.UpdateStatus)
			}
		}

		// 客户端配置获取（不需要认证，使用App Key）
		configs := v1.Group("/configs")
		{
			configs.GET("/:project_id/:environment", h.Config.GetConfig)
			configs.GET("/:project_id/:environment/:group_code", h.Config.GetGroupConfig)
		}

		// WebSocket配置变更推送
		ws := v1.Group("/ws")
		{
			ws.GET("/configs/:project_id/:environment", h.WebSocket.HandleWebSocket)
		}
	}
}
