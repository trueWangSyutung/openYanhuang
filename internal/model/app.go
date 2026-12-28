package model

import "github.com/google/uuid"

// App 应用（客户端）
type App struct {
	BaseModel
	ProjectID   uuid.UUID `gorm:"type:uuid;not null;index" json:"project_id"`
	Name        string    `gorm:"size:128;not null" json:"name"`
	PackageName string    `gorm:"size:128;not null;uniqueIndex" json:"package_name"` // 应用包名（如 com.example.app）
	AppKey      string    `gorm:"size:64;not null;uniqueIndex" json:"app_key"`       // 应用唯一标识
	AppSecret   string    `gorm:"size:512;not null" json:"-"`                        // AES-GCM 加密后的应用密钥
	Description string    `gorm:"size:512" json:"description"`
	Status      string    `gorm:"size:16;default:'active'" json:"status"` // active, disabled
	Project     Project   `gorm:"foreignKey:ProjectID" json:"project,omitempty"`
}
