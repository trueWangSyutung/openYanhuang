package model

import (
	"time"

	"github.com/google/uuid"
)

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
	StrategyID uuid.UUID   `gorm:"type:uuid;not null;index" json:"strategy_id"`
	Dimension  string      `gorm:"size:64;not null" json:"dimension"` // brand, model, os, app_version, ip_country, ip_province, ip_group
	Operator   string      `gorm:"size:16;not null" json:"operator"`  // in, not_in, eq, gte, lte, gt, lt
	Values     StringArray `gorm:"type:text[];not null" json:"values"`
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
	StrategyID uuid.UUID   `gorm:"type:uuid;not null;index" json:"strategy_id"`
	Type       string      `gorm:"size:32;not null" json:"type"` // device_id, ip, ip_cidr, ip_group, user_id
	Values     StringArray `gorm:"type:text[];not null" json:"values"`
}
