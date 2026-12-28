package model

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BaseModel 基础模型
type BaseModel struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// Project 项目
type Project struct {
	BaseModel
	Name        string `gorm:"size:128;not null" json:"name"`
	Code        string `gorm:"size:64;uniqueIndex;not null" json:"code"`
	Description string `gorm:"type:text" json:"description"`
}

// ConfigGroup 配置组合
type ConfigGroup struct {
	BaseModel
	ProjectID   uuid.UUID    `gorm:"type:uuid;not null;index;uniqueIndex:idx_project_group_code,priority:1,where:deleted_at IS NULL" json:"project_id"`
	Name        string       `gorm:"size:128;not null" json:"name"`
	Code        string       `gorm:"size:64;not null;uniqueIndex:idx_project_group_code,priority:2,where:deleted_at IS NULL" json:"code"`
	Description string       `gorm:"type:text" json:"description"`
	Tags        []string     `gorm:"type:text[]" json:"tags"`
	OwnerIDs    []uuid.UUID  `gorm:"type:uuid[]" json:"owner_ids"`
	Status      string       `gorm:"size:16;default:'active'" json:"status"`
	Project     Project      `gorm:"foreignKey:ProjectID" json:"project,omitempty"`
	ConfigItems []ConfigItem `gorm:"foreignKey:GroupID" json:"config_items,omitempty"`
}

// ConfigItem 配置项
type ConfigItem struct {
	BaseModel
	ProjectID    uuid.UUID       `gorm:"type:uuid;not null;index;uniqueIndex:idx_project_key,priority:1,where:deleted_at IS NULL" json:"project_id"`
	GroupID      uuid.UUID       `gorm:"type:uuid;not null;index" json:"group_id"`
	Key          string          `gorm:"size:128;not null;uniqueIndex:idx_project_key,priority:2,where:deleted_at IS NULL" json:"key"`
	ValueType    string          `gorm:"size:16;not null" json:"value_type"` // number, string, boolean
	DefaultValue string          `gorm:"not null" json:"default_value"`
	Description  string          `gorm:"size:512" json:"description"`
	Tags         []string        `gorm:"type:text[]" json:"tags"`
	Constraints  JSON            `gorm:"type:jsonb" json:"constraints"`
	Status       string          `gorm:"size:16;default:'draft'" json:"status"` // draft, pending_review, published, archived
	CreatedBy    uuid.UUID       `gorm:"type:uuid;not null" json:"created_by"`
	Group        ConfigGroup     `gorm:"foreignKey:GroupID" json:"group,omitempty"`
	Versions     []ConfigVersion `gorm:"foreignKey:ConfigItemID" json:"versions,omitempty"`
}

// ConfigVersion 配置版本
type ConfigVersion struct {
	BaseModel
	ConfigItemID  uuid.UUID  `gorm:"type:uuid;not null;index;uniqueIndex:idx_item_version,priority:1" json:"config_item_id"`
	VersionNumber int        `gorm:"not null;uniqueIndex:idx_item_version,priority:2" json:"version_number"`
	Value         string     `gorm:"not null" json:"value"`
	ChangeType    string     `gorm:"size:32;not null" json:"change_type"` // create, update, rollback, ab_switch
	ChangeDiff    JSON       `gorm:"type:jsonb" json:"change_diff"`
	PublishedBy   uuid.UUID  `gorm:"type:uuid" json:"published_by"`
	PublishedAt   time.Time  `json:"published_at"`
	ApprovalID    *uuid.UUID `gorm:"type:uuid" json:"approval_id"`
	ConfigItem    ConfigItem `gorm:"foreignKey:ConfigItemID" json:"config_item,omitempty"`
}

// ReleaseStrategy 放量策略
type ReleaseStrategy struct {
	BaseModel
	Name              string              `gorm:"size:128;not null" json:"name"`
	ProjectID         uuid.UUID           `gorm:"type:uuid;not null;index" json:"project_id"`
	ConfigGroupID     uuid.UUID           `gorm:"type:uuid;not null;index" json:"config_group_id"`
	Environment       string              `gorm:"size:32;not null" json:"environment"`
	Priority          int                 `gorm:"default:0" json:"priority"`
	RolloutPercentage int                 `gorm:"default:100" json:"rollout_percentage"`
	HashSalt          string              `gorm:"size:64" json:"hash_salt"`
	Enabled           bool                `gorm:"default:true" json:"enabled"`
	StartTime         *time.Time          `json:"start_time"`
	EndTime           *time.Time          `json:"end_time"`
	CreatedBy         uuid.UUID           `gorm:"type:uuid;not null" json:"created_by"`
	ConfigGroup       ConfigGroup         `gorm:"foreignKey:ConfigGroupID" json:"config_group,omitempty"`
	Conditions        []StrategyCondition `gorm:"foreignKey:StrategyID" json:"conditions,omitempty"`
	Overrides         []StrategyOverride  `gorm:"foreignKey:StrategyID" json:"overrides,omitempty"`
	Whitelists        []Whitelist         `gorm:"foreignKey:StrategyID" json:"whitelists,omitempty"`
}

// StrategyCondition 策略条件
type StrategyCondition struct {
	BaseModel
	StrategyID uuid.UUID `gorm:"type:uuid;not null;index" json:"strategy_id"`
	Dimension  string    `gorm:"size:64;not null" json:"dimension"` // brand, model, os, ip_region, etc.
	Operator   string    `gorm:"size:16;not null" json:"operator"`  // in, not_in, eq, gte, lte, etc.
	Values     []string  `gorm:"type:text[];not null" json:"values"`
}

// StrategyOverride 策略配置覆盖
type StrategyOverride struct {
	BaseModel
	StrategyID uuid.UUID `gorm:"type:uuid;not null;index" json:"strategy_id"`
	ConfigKey  string    `gorm:"size:128;not null" json:"config_key"`
	Value      string    `gorm:"not null" json:"value"`
}

// Whitelist 白名单
type Whitelist struct {
	BaseModel
	StrategyID uuid.UUID `gorm:"type:uuid;not null;index" json:"strategy_id"`
	Type       string    `gorm:"size:32;not null" json:"type"` // device_id, ip, user_id
	Values     []string  `gorm:"type:text[];not null" json:"values"`
}

// Experiment AB实验
type Experiment struct {
	BaseModel
	Name          string                `gorm:"size:128;not null" json:"name"`
	ProjectID     uuid.UUID             `gorm:"type:uuid;not null;index" json:"project_id"`
	ConfigGroupID uuid.UUID             `gorm:"type:uuid;not null;index" json:"config_group_id"`
	Environment   string                `gorm:"size:32;not null" json:"environment"`
	Description   string                `gorm:"type:text" json:"description"`
	Hypothesis    string                `gorm:"type:text" json:"hypothesis"`
	Status        string                `gorm:"size:16;default:'draft'" json:"status"` // draft, pending_review, ready, running, paused, concluded, terminated
	HashSalt      string                `gorm:"size:64;not null" json:"hash_salt"`
	StartTime     *time.Time            `json:"start_time"`
	EndTime       *time.Time            `json:"end_time"`
	CreatedBy     uuid.UUID             `gorm:"type:uuid;not null" json:"created_by"`
	ConfigGroup   ConfigGroup           `gorm:"foreignKey:ConfigGroupID" json:"config_group,omitempty"`
	Variants      []Variant             `gorm:"foreignKey:ExperimentID" json:"variants,omitempty"`
	Targeting     []ExperimentTargeting `gorm:"foreignKey:ExperimentID" json:"targeting,omitempty"`
	Metrics       []ExperimentMetric    `gorm:"foreignKey:ExperimentID" json:"metrics,omitempty"`
}

// Variant 实验变体
type Variant struct {
	BaseModel
	ExperimentID  uuid.UUID `gorm:"type:uuid;not null;index" json:"experiment_id"`
	Name          string    `gorm:"size:64;not null" json:"name"`
	IsControl     bool      `gorm:"default:false" json:"is_control"`
	ConfigValues  JSON      `gorm:"type:jsonb;not null" json:"config_values"`
	TrafficWeight int       `gorm:"not null" json:"traffic_weight"`
}

// ExperimentTargeting 实验定向
type ExperimentTargeting struct {
	BaseModel
	ExperimentID uuid.UUID `gorm:"type:uuid;not null;index" json:"experiment_id"`
	Dimension    string    `gorm:"size:64;not null" json:"dimension"`
	Operator     string    `gorm:"size:16;not null" json:"operator"`
	Values       []string  `gorm:"type:text[];not null" json:"values"`
}

// ExperimentMetric 实验指标
type ExperimentMetric struct {
	BaseModel
	ExperimentID uuid.UUID `gorm:"type:uuid;not null;index" json:"experiment_id"`
	Name         string    `gorm:"size:64;not null" json:"name"`
	Type         string    `gorm:"size:16;not null" json:"type"` // counter, gauge, histogram
	Unit         string    `gorm:"size:32" json:"unit"`
	Aggregation  string    `gorm:"size:16;not null" json:"aggregation"` // sum, avg, p50, p95, p99
	IsPrimary    bool      `gorm:"default:false" json:"is_primary"`
}

// ApprovalTicket 审批单
type ApprovalTicket struct {
	BaseModel
	ProjectID      uuid.UUID        `gorm:"type:uuid;not null;index" json:"project_id"`
	Type           string           `gorm:"size:32;not null" json:"type"` // config_publish, config_rollback, experiment_start, etc.
	TargetID       uuid.UUID        `gorm:"type:uuid;not null" json:"target_id"`
	TargetSnapshot JSON             `gorm:"type:jsonb;not null" json:"target_snapshot"`
	ChangeDiff     JSON             `gorm:"type:jsonb" json:"change_diff"`
	Environment    string           `gorm:"size:32;not null" json:"environment"`
	Status         string           `gorm:"size:16;default:'pending'" json:"status"`  // pending, approved, rejected, completed, cancelled
	Priority       string           `gorm:"size:16;default:'normal'" json:"priority"` // low, normal, high, critical
	SubmitterID    uuid.UUID        `gorm:"type:uuid;not null" json:"submitter_id"`
	SubmitReason   string           `gorm:"type:text" json:"submit_reason"`
	ResolvedAt     *time.Time       `json:"resolved_at"`
	Records        []ApprovalRecord `gorm:"foreignKey:TicketID" json:"records,omitempty"`
}

// ApprovalRecord 审批记录
type ApprovalRecord struct {
	BaseModel
	TicketID   uuid.UUID `gorm:"type:uuid;not null;index" json:"ticket_id"`
	ApproverID uuid.UUID `gorm:"type:uuid;not null" json:"approver_id"`
	Action     string    `gorm:"size:16;not null" json:"action"` // approve, reject, comment
	Comment    string    `gorm:"type:text" json:"comment"`
	ActionAt   time.Time `json:"action_at"`
}

// User 用户
type User struct {
	BaseModel
	Username           string `gorm:"size:64;uniqueIndex;not null" json:"username"`
	Email              string `gorm:"size:128;uniqueIndex;not null" json:"email"`
	PasswordHash       string `gorm:"size:128;not null" json:"-"`
	FullName           string `gorm:"size:128" json:"full_name"`
	Status             string `gorm:"size:16;default:'active'" json:"status"`    // active, disabled
	NeedChangePassword bool   `gorm:"default:false" json:"need_change_password"` // 是否需要修改密码
	Roles              []Role `gorm:"many2many:user_roles;" json:"roles,omitempty"`
}

// Role 角色
type Role struct {
	BaseModel
	Name        string       `gorm:"size:64;uniqueIndex;not null" json:"name"`
	Code        string       `gorm:"size:32;uniqueIndex;not null" json:"code"`
	Description string       `gorm:"size:256" json:"description"`
	Permissions []Permission `gorm:"many2many:role_permissions;" json:"permissions,omitempty"`
}

// Permission 权限
type Permission struct {
	BaseModel
	Resource string `gorm:"size:64;not null;uniqueIndex:idx_permission_resource_action,priority:1,where:deleted_at IS NULL" json:"resource"`
	Action   string `gorm:"size:32;not null;uniqueIndex:idx_permission_resource_action,priority:2,where:deleted_at IS NULL" json:"action"`
	Name     string `gorm:"size:128;not null" json:"name"`
}

// UserRole 用户角色关联
type UserRole struct {
	UserID    uuid.UUID  `gorm:"type:uuid;not null;primaryKey"`
	RoleID    uuid.UUID  `gorm:"type:uuid;not null;primaryKey"`
	ProjectID *uuid.UUID `gorm:"type:uuid"` // 项目级角色，为空表示全局角色
}

// RolePermission 角色权限关联
type RolePermission struct {
	RoleID       uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	PermissionID uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
}

// AuditLog 审计日志
type AuditLog struct {
	BaseModel
	ActorID        uuid.UUID `gorm:"type:uuid;not null;index" json:"actor_id"`
	Action         string    `gorm:"size:64;not null" json:"action"`
	ResourceType   string    `gorm:"size:64;not null" json:"resource_type"`
	ResourceID     uuid.UUID `gorm:"type:uuid" json:"resource_id"`
	BeforeSnapshot JSON      `gorm:"type:jsonb" json:"before_snapshot"`
	AfterSnapshot  JSON      `gorm:"type:jsonb" json:"after_snapshot"`
	IPAddress      string    `gorm:"size:45" json:"ip_address"`
	UserAgent      string    `gorm:"type:text" json:"user_agent"`
}

// App 应用（客户端）
type App struct {
	BaseModel
	ProjectID   uuid.UUID `gorm:"type:uuid;not null;index" json:"project_id"`
	Name        string    `gorm:"size:128;not null" json:"name"`
	PackageName string    `gorm:"size:128;not null;uniqueIndex" json:"package_name"` // 应用包名（如 com.example.app）
	AppKey      string    `gorm:"size:64;not null;uniqueIndex" json:"app_key"`       // 应用唯一标识
	AppSecret   string    `gorm:"size:128;not null" json:"-"`                        // 应用密钥（用于签名验证）
	Description string    `gorm:"size:512" json:"description"`
	Status      string    `gorm:"size:16;default:'active'" json:"status"` // active, disabled
	Project     Project   `gorm:"foreignKey:ProjectID" json:"project,omitempty"`
}

// JSON 自定义JSON类型
type JSON map[string]interface{}

// AutoMigrate 自动迁移数据库
func AutoMigrate(db *gorm.DB) error {
	// 修复历史遗留的单列唯一索引（会导致 code/key 全局唯一）
	dropLegacyUniqueIndex(db, "config_groups", "idx_project_group_code", "project_id")
	dropLegacyUniqueIndex(db, "config_items", "idx_project_key", "project_id")
	db.Exec("DROP INDEX IF EXISTS idx_item_version")

	models := []interface{}{
		&Project{},
		&ConfigGroup{},
		&ConfigItem{},
		&ConfigVersion{},
		&ReleaseStrategy{},
		&StrategyCondition{},
		&StrategyOverride{},
		&Whitelist{},
		&Experiment{},
		&Variant{},
		&ExperimentTargeting{},
		&ExperimentMetric{},
		&ApprovalTicket{},
		&ApprovalRecord{},
		&User{},
		&Role{},
		&Permission{},
		&AuditLog{},
		&App{},
	}

	return db.AutoMigrate(models...)
}

func dropLegacyUniqueIndex(db *gorm.DB, table, indexName, compositeColumn string) {
	var indexDef string
	err := db.Raw(
		"SELECT indexdef FROM pg_indexes WHERE schemaname = current_schema() AND tablename = ? AND indexname = ?",
		table, indexName,
	).Scan(&indexDef).Error
	if err != nil || indexDef == "" {
		return
	}
	if !strings.Contains(indexDef, compositeColumn) {
		db.Exec("DROP INDEX IF EXISTS " + indexName)
	}
}
