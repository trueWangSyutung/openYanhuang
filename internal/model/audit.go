package model

import "github.com/google/uuid"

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
