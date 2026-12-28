package model

import (
	"time"

	"github.com/google/uuid"
)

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
	ChangeType    string     `gorm:"size:32;not null" json:"change_type"` // create, update, rollback, ab_switch, release, env_sync
	ChangeDiff    JSON       `gorm:"type:jsonb" json:"change_diff"`
	PublishedBy   uuid.UUID  `gorm:"type:uuid" json:"published_by"`
	PublishedAt   time.Time  `json:"published_at"`
	ApprovalID    *uuid.UUID `gorm:"type:uuid" json:"approval_id"`
	ConfigItem    ConfigItem `gorm:"foreignKey:ConfigItemID" json:"config_item,omitempty"`
}
