package service

import (
	"database/sql"

	"github.com/yanhuang/yanhuang/internal/cache"
	"github.com/yanhuang/yanhuang/internal/config"
	"github.com/yanhuang/yanhuang/internal/observability"
	"github.com/yanhuang/yanhuang/internal/realtime"
	"github.com/yanhuang/yanhuang/internal/repository"
)

// Service 服务接口集合
type Service struct {
	repo    *repository.Repository
	cfg     *config.Config
	Metrics *observability.Metrics

	// 各领域服务
	Project          ProjectService
	ConfigGroup      ConfigGroupService
	ConfigItem       ConfigItemService
	ReleaseStrategy  ReleaseStrategyService
	Experiment       ExperimentService
	Approval         ApprovalService
	User             UserService
	Auth             AuthService
	AuditLog         AuditLogService
	Config           ConfigService
	App              AppService
	Device           DeviceService
	Environment      EnvironmentService
	IPGroup          IPGroupService
	Access           AccessService
	ExperimentMetric ExperimentMetricService
	ApprovalRule     ApprovalRuleService
	ApprovalTemplate ApprovalTemplateService
	Notification     NotificationService
	Role             RoleService
	Analytics        AnalyticsService
	AI               AIService
}

// New 创建服务实例
func New(repo *repository.Repository, cfg *config.Config, c *cache.Cache, hub *realtime.Hub, metrics *observability.Metrics, analyticsDB *sql.DB) *Service {
	svc := &Service{
		repo:    repo,
		cfg:     cfg,
		Metrics: metrics,
	}

	svc.Project = NewProjectService(repo, c, hub)
	svc.ConfigGroup = NewConfigGroupService(repo, c, hub)
	svc.ConfigItem = NewConfigItemService(repo, c, hub)
	svc.ReleaseStrategy = NewReleaseStrategyService(repo, c, hub)
	svc.Experiment = NewExperimentService(repo, c, hub)
	svc.Notification = NewNotificationService(repo, cfg)
	svc.Approval = NewApprovalService(repo, cfg, c, hub, svc.Notification)
	svc.ApprovalRule = NewApprovalRuleService(repo, c, hub, svc.Notification)
	svc.ApprovalTemplate = NewApprovalTemplateService(repo)
	svc.User = NewUserService(repo)
	svc.Auth = NewAuthService(repo, cfg, c)
	svc.AuditLog = NewAuditLogService(repo, cfg)
	svc.App = NewAppService(repo, cfg)
	svc.Access = NewAccessService(repo)
	svc.IPGroup = NewIPGroupService(repo)
	svc.Environment = NewEnvironmentService(repo, c, hub)
	svc.ExperimentMetric = NewExperimentMetricService(repo, cfg)
	svc.Role = NewRoleService(repo)
	svc.Analytics = NewAnalyticsService(repo, analyticsDB, &analyticsConfig{
		MaxRows:        cfg.Analytics.MaxRows,
		TimeoutSeconds: cfg.Analytics.TimeoutSeconds,
		CacheTTL:       cfg.Analytics.CacheTTL,
	}, newCacheAdapter(c))
	svc.Device = NewDeviceService(repo, cfg, svc.Access)
	svc.Config = NewConfigService(repo, c, cfg, svc.Device, svc.IPGroup)
	svc.AI = NewAIService(repo, cfg, c, svc.Analytics, svc.ExperimentMetric, svc.Approval, svc.Notification)

	return svc
}
