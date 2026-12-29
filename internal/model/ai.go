package model

import (
	"time"

	"github.com/google/uuid"
)

// AIModel is a configured large-language-model endpoint.
type AIModel struct {
	BaseModel
	Name            string  `gorm:"size:64;not null" json:"name"`
	Provider        string  `gorm:"size:32;not null;default:'openai'" json:"provider"`
	BaseURL         string  `gorm:"size:255;not null" json:"base_url"`
	Model           string  `gorm:"size:128;not null" json:"model"`
	APIKeyEncrypted string  `gorm:"type:text" json:"-"`
	Temperature     float64 `gorm:"default:0.1" json:"temperature"`
	MaxTokens       int     `gorm:"default:2048" json:"max_tokens"`
	Enabled         bool    `gorm:"default:true" json:"enabled"`
	IsDefault       bool    `gorm:"default:false" json:"is_default"`
}

// AIUsageLog records one model call for cost analytics and audit.
type AIUsageLog struct {
	BaseModel
	UserID           uuid.UUID  `gorm:"type:uuid;index" json:"user_id"`
	ProjectID        *uuid.UUID `gorm:"type:uuid;index" json:"project_id"`
	Scene            string     `gorm:"size:32;index" json:"scene"`
	Model            string     `gorm:"size:128" json:"model"`
	PromptTokens     int64      `json:"prompt_tokens"`
	CompletionTokens int64      `json:"completion_tokens"`
	TotalTokens      int64      `json:"total_tokens"`
	LatencyMs        int64      `json:"latency_ms"`
	Status           string     `gorm:"size:16;index" json:"status"`
	Error            string     `gorm:"type:text" json:"error"`
	RequestID        string     `gorm:"size:64" json:"request_id"`
	Metadata         JSON       `gorm:"type:jsonb" json:"metadata"`
}

// AIQuota is a token budget scope. ScopeType is global or project.
type AIQuota struct {
	BaseModel
	ScopeType         string     `gorm:"size:16;not null;default:'global';uniqueIndex:idx_ai_quota_scope,priority:1,where:deleted_at IS NULL" json:"scope_type"`
	ScopeID           *uuid.UUID `gorm:"type:uuid;uniqueIndex:idx_ai_quota_scope,priority:2,where:deleted_at IS NULL" json:"scope_id"`
	DailyTokenLimit   int64      `gorm:"not null;default:0" json:"daily_token_limit"`
	MonthlyTokenLimit int64      `gorm:"not null;default:0" json:"monthly_token_limit"`
	Enabled           bool       `gorm:"default:true" json:"enabled"`
}

// AIInspectionAlert stores deduplicated anomaly alerts with silence window.
type AIInspectionAlert struct {
	BaseModel
	ProjectID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"project_id"`
	Category     string     `gorm:"size:64;not null;index" json:"category"`
	Fingerprint  string     `gorm:"size:128;not null;uniqueIndex:idx_ai_alert_fingerprint,where:deleted_at IS NULL" json:"fingerprint"`
	Severity     string     `gorm:"size:16;not null;default:'warning'" json:"severity"`
	Summary      string     `gorm:"type:text" json:"summary"`
	Attribution  string     `gorm:"type:text" json:"attribution"`
	Details      JSON       `gorm:"type:jsonb" json:"details"`
	Status       string     `gorm:"size:16;not null;default:'open'" json:"status"`
	FirstSeenAt  time.Time  `json:"first_seen_at"`
	LastSeenAt   time.Time  `json:"last_seen_at"`
	NotifiedAt   *time.Time `json:"notified_at"`
	SilenceUntil *time.Time `json:"silence_until"`
}
