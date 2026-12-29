package model

import (
	"time"

	"github.com/google/uuid"
)

// Device 已授权注册的设备
type Device struct {
	BaseModel
	ProjectID      uuid.UUID  `gorm:"type:uuid;not null;index;uniqueIndex:idx_device_project_env_id,priority:1,where:deleted_at IS NULL" json:"project_id"`
	Environment    string     `gorm:"size:32;not null;uniqueIndex:idx_device_project_env_id,priority:2,where:deleted_at IS NULL" json:"environment"`
	DeviceID       string     `gorm:"size:128;not null;uniqueIndex:idx_device_project_env_id,priority:3,where:deleted_at IS NULL" json:"device_id"`
	AppID          uuid.UUID  `gorm:"type:uuid;not null;index" json:"app_id"`
	Manufacturer   string     `gorm:"size:64;index" json:"manufacturer"`
	Brand          string     `gorm:"size:64;index" json:"brand"`
	Model          string     `gorm:"size:128;index" json:"model"`
	OS             string     `gorm:"size:32;index" json:"os"`
	OSVersion      string     `gorm:"size:64;index" json:"os_version"`
	ROMVersion     string     `gorm:"size:64;index" json:"rom_version"`
	AppVersion     string     `gorm:"size:64" json:"app_version"`
	Status         string     `gorm:"size:16;default:'registered';index" json:"status"`
	ConsentGranted bool       `gorm:"default:false" json:"consent_granted"`
	FirstSeenAt    time.Time  `gorm:"not null" json:"first_seen_at"`
	LastSeenAt     *time.Time `gorm:"index" json:"last_seen_at"`
	EventCount     int64      `gorm:"default:0" json:"event_count"`
	Online         bool       `gorm:"-" json:"online"`
	App            App        `gorm:"foreignKey:AppID" json:"app,omitempty"`
}

// DeviceEvent 是设备埋点事件。实际物理表按 event_time 日分区创建。
type DeviceEvent struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	EventID      string    `gorm:"size:128;not null" json:"event_id"`
	ProjectID    uuid.UUID `gorm:"type:uuid;not null" json:"project_id"`
	AppID        uuid.UUID `gorm:"type:uuid;not null" json:"app_id"`
	DeviceID     string    `gorm:"size:128;not null" json:"device_id"`
	Environment  string    `gorm:"size:32" json:"environment"`
	EventName    string    `gorm:"size:64;not null" json:"event_name"`
	EventTime    time.Time `gorm:"type:timestamptz;primaryKey" json:"event_time"`
	Payload      JSON      `gorm:"type:jsonb" json:"payload,omitempty"`
	PayloadBytes int64     `json:"payload_bytes"`
	IngestedAt   time.Time `gorm:"type:timestamptz" json:"ingested_at"`
}

// TableName 指定分区父表名称
func (DeviceEvent) TableName() string {
	return "device_events"
}
