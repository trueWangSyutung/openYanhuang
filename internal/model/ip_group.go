package model

import "github.com/google/uuid"

// IPGroup IP 地址组
type IPGroup struct {
	BaseModel
	ProjectID   uuid.UUID   `gorm:"type:uuid;not null;uniqueIndex:idx_ip_group_project_code,priority:1,where:deleted_at IS NULL" json:"project_id"`
	Name        string      `gorm:"size:128;not null" json:"name"`
	Code        string      `gorm:"size:64;not null;uniqueIndex:idx_ip_group_project_code,priority:2,where:deleted_at IS NULL" json:"code"`
	Description string      `gorm:"type:text" json:"description"`
	Tags        []string    `gorm:"type:text[]" json:"tags"`
	Status      string      `gorm:"size:16;default:'active'" json:"status"`
	Addresses   []IPAddress `gorm:"foreignKey:GroupID" json:"addresses,omitempty"`
}

// IPAddress IP 地址或 CIDR
type IPAddress struct {
	BaseModel
	GroupID uuid.UUID `gorm:"type:uuid;not null;index" json:"group_id"`
	CIDR    string    `gorm:"size:128;not null" json:"cidr"`
	Comment string    `gorm:"size:256" json:"comment"`
}
