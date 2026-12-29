package repository

import (
	"gorm.io/gorm"
)

// Repository 仓储接口集合
type Repository struct {
	db *gorm.DB

	// 各领域仓储
	Project          ProjectRepository
	ConfigGroup      ConfigGroupRepository
	ConfigItem       ConfigItemRepository
	ConfigVersion    ConfigVersionRepository
	ReleaseStrategy  ReleaseStrategyRepository
	Experiment       ExperimentRepository
	Approval         ApprovalRepository
	User             UserRepository
	Role             RoleRepository
	Permission       PermissionRepository
	AuditLog         AuditLogRepository
	App              AppRepository
	Device           DeviceRepository
	Environment      EnvironmentRepository
	IPGroup          IPGroupRepository
	ApprovalRule     ApprovalRuleRepository
	Notification     NotificationChannelRepository
	ExperimentMetric ExperimentMetricRepository
}

// New 创建仓储实例
func New(db *gorm.DB) *Repository {
	return &Repository{
		db:               db,
		Project:          NewProjectRepository(db),
		ConfigGroup:      NewConfigGroupRepository(db),
		ConfigItem:       NewConfigItemRepository(db),
		ConfigVersion:    NewConfigVersionRepository(db),
		ReleaseStrategy:  NewReleaseStrategyRepository(db),
		Experiment:       NewExperimentRepository(db),
		Approval:         NewApprovalRepository(db),
		User:             NewUserRepository(db),
		Role:             NewRoleRepository(db),
		Permission:       NewPermissionRepository(db),
		AuditLog:         NewAuditLogRepository(db),
		App:              NewAppRepository(db),
		Device:           NewDeviceRepository(db),
		Environment:      NewEnvironmentRepository(db),
		IPGroup:          NewIPGroupRepository(db),
		ApprovalRule:     NewApprovalRuleRepository(db),
		Notification:     NewNotificationChannelRepository(db),
		ExperimentMetric: NewExperimentMetricRepository(db),
	}
}

// Transaction 执行事务
func (r *Repository) Transaction(fn func(tx *gorm.DB) error) error {
	return r.db.Transaction(fn)
}

// DB returns the repository database handle.
func (r *Repository) DB() *gorm.DB {
	return r.db
}
