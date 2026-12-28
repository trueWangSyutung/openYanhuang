package model

import "github.com/google/uuid"

// Environment 项目环境实体
type Environment struct {
	BaseModel
	ProjectID   uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_environment_project_code,priority:1,where:deleted_at IS NULL" json:"project_id"`
	Code        string    `gorm:"size:64;not null;uniqueIndex:idx_environment_project_code,priority:2,where:deleted_at IS NULL" json:"code"`
	Name        string    `gorm:"size:128;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Sort        int       `gorm:"default:0" json:"sort"`
	Status      string    `gorm:"size:16;default:'active'" json:"status"`
	IsDefault   bool      `gorm:"default:false" json:"is_default"`
}
