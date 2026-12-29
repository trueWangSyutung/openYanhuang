package model

import "github.com/google/uuid"

// EnvironmentSyncRecord stores a reversible cross-environment sync snapshot.
type EnvironmentSyncRecord struct {
	BaseModel
	ProjectID         uuid.UUID `gorm:"type:uuid;not null;index" json:"project_id"`
	SourceEnvironment string    `gorm:"size:64;not null" json:"source_environment"`
	TargetEnvironment string    `gorm:"size:64;not null" json:"target_environment"`
	CreatedCount      int       `gorm:"not null;default:0" json:"created_count"`
	UpdatedCount      int       `gorm:"not null;default:0" json:"updated_count"`
	Status            string    `gorm:"size:16;not null;default:'applied';index" json:"status"`
	Snapshot          RawJSON   `gorm:"type:jsonb;not null" json:"snapshot"`
	InitiatedBy       uuid.UUID `gorm:"type:uuid;not null" json:"initiated_by"`
}
