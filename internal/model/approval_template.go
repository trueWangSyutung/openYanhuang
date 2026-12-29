package model

import "github.com/google/uuid"

// ApprovalTemplate is a reusable approval-rule blueprint.
type ApprovalTemplate struct {
	BaseModel
	Name           string    `gorm:"size:128;not null" json:"name"`
	Code           string    `gorm:"size:64;not null;uniqueIndex:idx_approval_template_code,where:deleted_at IS NULL" json:"code"`
	Description    string    `gorm:"type:text" json:"description"`
	Category       string    `gorm:"size:64;index" json:"category"`
	ApprovalType   string    `gorm:"size:32;not null" json:"approval_type"`
	Environment    string    `gorm:"size:32;not null;default:'*'" json:"environment"`
	Priority       string    `gorm:"size:16;not null;default:'normal'" json:"priority"`
	Mode           string    `gorm:"size:16;not null;default:'serial'" json:"mode"`
	TimeoutSeconds int       `gorm:"not null;default:0" json:"timeout_seconds"`
	TimeoutAction  string    `gorm:"size:16;not null;default:'hold'" json:"timeout_action"`
	Definition     RawJSON   `gorm:"type:jsonb;not null" json:"definition"`
	Official       bool      `gorm:"default:false;index" json:"official"`
	InstallCount   int       `gorm:"not null;default:0" json:"install_count"`
	CreatedBy      uuid.UUID `gorm:"type:uuid;not null" json:"created_by"`
}
