package model

import (
	"time"

	"github.com/google/uuid"
)

// ExperimentMetricReport 实验指标上报记录。物理表按 reported_at 日分区。
type ExperimentMetricReport struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	ReportID     string    `gorm:"size:128;not null" json:"report_id"`
	ProjectID    uuid.UUID `gorm:"type:uuid;not null" json:"project_id"`
	ExperimentID uuid.UUID `gorm:"type:uuid;not null" json:"experiment_id"`
	VariantID    uuid.UUID `gorm:"type:uuid;not null" json:"variant_id"`
	MetricName   string    `gorm:"size:64;not null" json:"metric_name"`
	Value        float64   `json:"value"`
	Count        int64     `json:"count"`
	DeviceID     string    `gorm:"size:128" json:"device_id"`
	ReportedAt   time.Time `gorm:"type:timestamptz;primaryKey" json:"reported_at"`
	IngestedAt   time.Time `gorm:"type:timestamptz" json:"ingested_at"`
	Metadata     JSON      `gorm:"type:jsonb" json:"metadata,omitempty"`
}

func (ExperimentMetricReport) TableName() string {
	return "experiment_metric_reports"
}
