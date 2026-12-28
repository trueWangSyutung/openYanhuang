package model

import (
	"time"

	"github.com/google/uuid"
)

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
