package model

import (
	"time"

	"github.com/google/uuid"
)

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
	ExperimentID uuid.UUID   `gorm:"type:uuid;not null;index" json:"experiment_id"`
	Dimension    string      `gorm:"size:64;not null" json:"dimension"`
	Operator     string      `gorm:"size:16;not null" json:"operator"`
	Values       StringArray `gorm:"type:text[];not null" json:"values"`
}

// ExperimentMetric 实验指标定义
type ExperimentMetric struct {
	BaseModel
	ExperimentID uuid.UUID `gorm:"type:uuid;not null;index" json:"experiment_id"`
	Name         string    `gorm:"size:64;not null" json:"name"`
	Type         string    `gorm:"size:16;not null" json:"type"`        // counter, gauge, histogram
	Unit         string    `gorm:"size:32" json:"unit"`                 // count, ms, higher, lower
	Aggregation  string    `gorm:"size:16;not null" json:"aggregation"` // sum, avg, p50, p95, p99
	IsPrimary    bool      `gorm:"default:false" json:"is_primary"`
}
