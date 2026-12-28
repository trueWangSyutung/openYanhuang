package model

import (
	"time"

	"github.com/google/uuid"
)

// ApprovalRule 可配置审批规则
type ApprovalRule struct {
	BaseModel
	ProjectID        uuid.UUID          `gorm:"type:uuid;not null;index" json:"project_id"`
	Name             string             `gorm:"size:128;not null" json:"name"`
	Type             string             `gorm:"size:32;not null" json:"type"`
	Environment      string             `gorm:"size:32;not null;default:'*'" json:"environment"`
	Priority         string             `gorm:"size:16;default:'normal'" json:"priority"`
	Mode             string             `gorm:"size:16;default:'serial'" json:"mode"`
	TimeoutSeconds   int                `gorm:"default:0" json:"timeout_seconds"`
	TimeoutAction    string             `gorm:"size:16;default:'hold'" json:"timeout_action"`
	Enabled          bool               `gorm:"default:true" json:"enabled"`
	NotifyChannelIDs []uuid.UUID        `gorm:"type:uuid[]" json:"notify_channel_ids"`
	Steps            []ApprovalRuleStep `gorm:"foreignKey:RuleID" json:"steps,omitempty"`
}

// ApprovalRuleStep 审批规则节点
type ApprovalRuleStep struct {
	BaseModel
	RuleID     uuid.UUID  `gorm:"type:uuid;not null;index" json:"rule_id"`
	Order      int        `gorm:"not null" json:"order"`
	ApproverID *uuid.UUID `gorm:"type:uuid" json:"approver_id"`
	RoleCode   string     `gorm:"size:32" json:"role_code"`
	Required   bool       `gorm:"default:true" json:"required"`
}

// ApprovalNotificationLog 审批通知发送记录
type ApprovalNotificationLog struct {
	BaseModel
	TicketID  uuid.UUID `gorm:"type:uuid;not null;index" json:"ticket_id"`
	ChannelID uuid.UUID `gorm:"type:uuid;not null;index" json:"channel_id"`
	Event     string    `gorm:"size:32;not null" json:"event"`
	Status    string    `gorm:"size:16;not null" json:"status"`
	Error     string    `gorm:"type:text" json:"error"`
	SentAt    time.Time `json:"sent_at"`
}

// NotificationChannel 通知渠道配置。ConfigEncrypted 保存 AES-GCM 密文。
type NotificationChannel struct {
	BaseModel
	ProjectID       uuid.UUID `gorm:"type:uuid;not null;index" json:"project_id"`
	Name            string    `gorm:"size:128;not null" json:"name"`
	Type            string    `gorm:"size:32;not null" json:"type"`
	Enabled         bool      `gorm:"default:true" json:"enabled"`
	ConfigEncrypted string    `gorm:"type:text" json:"-"`
}
