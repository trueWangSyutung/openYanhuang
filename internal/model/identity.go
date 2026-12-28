package model

import "github.com/google/uuid"

// User 用户
type User struct {
	BaseModel
	Username           string `gorm:"size:64;uniqueIndex;not null" json:"username"`
	Email              string `gorm:"size:128;uniqueIndex;not null" json:"email"`
	PasswordHash       string `gorm:"size:128;not null" json:"-"`
	FullName           string `gorm:"size:128" json:"full_name"`
	Status             string `gorm:"size:16;default:'active'" json:"status"`    // active, disabled
	NeedChangePassword bool   `gorm:"default:false" json:"need_change_password"` // 是否需要修改密码
	TotpEnabled        bool   `gorm:"default:false" json:"totp_enabled"`
	TotpSecret         string `gorm:"type:text" json:"-"`
	Roles              []Role `gorm:"many2many:user_roles;" json:"roles,omitempty"`
}

// Role 角色
type Role struct {
	BaseModel
	Name        string       `gorm:"size:64;uniqueIndex;not null" json:"name"`
	Code        string       `gorm:"size:32;uniqueIndex;not null" json:"code"`
	Description string       `gorm:"size:256" json:"description"`
	ProjectID   *uuid.UUID   `gorm:"-" json:"project_id,omitempty"`
	Permissions []Permission `gorm:"many2many:role_permissions;" json:"permissions,omitempty"`
}

// Permission 权限
type Permission struct {
	BaseModel
	Resource string `gorm:"size:64;not null;uniqueIndex:idx_permission_resource_action,priority:1,where:deleted_at IS NULL" json:"resource"`
	Action   string `gorm:"size:32;not null;uniqueIndex:idx_permission_resource_action,priority:2,where:deleted_at IS NULL" json:"action"`
	Name     string `gorm:"size:128;not null" json:"name"`
}

// UserRole 用户角色关联
type UserRole struct {
	UserID    uuid.UUID  `gorm:"type:uuid;not null;primaryKey"`
	RoleID    uuid.UUID  `gorm:"type:uuid;not null;primaryKey"`
	ProjectID *uuid.UUID `gorm:"type:uuid"` // 项目级角色，为空表示全局角色
}

// RolePermission 角色权限关联
type RolePermission struct {
	RoleID       uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
	PermissionID uuid.UUID `gorm:"type:uuid;not null;primaryKey"`
}
