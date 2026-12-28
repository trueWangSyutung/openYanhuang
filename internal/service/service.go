package service

import (
	"github.com/yanhuang/yanhuang/internal/cache"
	"github.com/yanhuang/yanhuang/internal/config"
	"github.com/yanhuang/yanhuang/internal/realtime"
	"github.com/yanhuang/yanhuang/internal/repository"
)

// Service 服务接口集合
type Service struct {
	repo *repository.Repository
	cfg  *config.Config

	// 各领域服务
	Project         ProjectService
	ConfigGroup     ConfigGroupService
	ConfigItem      ConfigItemService
	ReleaseStrategy ReleaseStrategyService
	Experiment      ExperimentService
	Approval        ApprovalService
	User            UserService
	Auth            AuthService
	AuditLog        AuditLogService
	Config          ConfigService
	App             AppService
}

// New 创建服务实例
func New(repo *repository.Repository, cfg *config.Config, c *cache.Cache, hub *realtime.Hub) *Service {
	svc := &Service{
		repo: repo,
		cfg:  cfg,
	}

	svc.Project = NewProjectService(repo, c, hub)
	svc.ConfigGroup = NewConfigGroupService(repo, c, hub)
	svc.ConfigItem = NewConfigItemService(repo, c, hub)
	svc.ReleaseStrategy = NewReleaseStrategyService(repo, c, hub)
	svc.Experiment = NewExperimentService(repo, c, hub)
	svc.Approval = NewApprovalService(repo, c, hub)
	svc.User = NewUserService(repo)
	svc.Auth = NewAuthService(repo, cfg)
	svc.AuditLog = NewAuditLogService(repo)
	svc.Config = NewConfigService(repo, c)
	svc.App = NewAppService(repo)

	return svc
}
