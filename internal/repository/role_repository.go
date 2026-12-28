package repository

import (
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// RoleRepository 角色仓储接口
type RoleRepository interface {
	Create(role *model.Role) error
	GetByID(id uuid.UUID) (*model.Role, error)
	GetByCode(code string) (*model.Role, error)
	Update(role *model.Role) error
	Delete(id uuid.UUID) error
	List(page, pageSize int) ([]model.Role, int64, error)
	AddPermission(roleID, permissionID uuid.UUID) error
	RemovePermission(roleID, permissionID uuid.UUID) error
	GetRolePermissions(roleID uuid.UUID) ([]model.Permission, error)
}

type roleRepository struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) RoleRepository {
	return &roleRepository{db: db}
}

func (r *roleRepository) Create(role *model.Role) error {
	return r.db.Create(role).Error
}

func (r *roleRepository) GetByID(id uuid.UUID) (*model.Role, error) {
	var role model.Role
	err := r.db.Preload("Permissions").Where("id = ?", id).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) GetByCode(code string) (*model.Role, error) {
	var role model.Role
	err := r.db.Preload("Permissions").Where("code = ?", code).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) Update(role *model.Role) error {
	return r.db.Save(role).Error
}

func (r *roleRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.Role{}, id).Error
}

func (r *roleRepository) List(page, pageSize int) ([]model.Role, int64, error) {
	var roles []model.Role
	var total int64

	r.db.Model(&model.Role{}).Count(&total)

	offset := (page - 1) * pageSize
	err := r.db.Preload("Permissions").Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&roles).Error
	if err != nil {
		return nil, 0, err
	}

	return roles, total, nil
}

func (r *roleRepository) AddPermission(roleID, permissionID uuid.UUID) error {
	rolePermission := model.RolePermission{
		RoleID:       roleID,
		PermissionID: permissionID,
	}
	return r.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&rolePermission).Error
}

func (r *roleRepository) RemovePermission(roleID, permissionID uuid.UUID) error {
	return r.db.Where("role_id = ? AND permission_id = ?", roleID, permissionID).Delete(&model.RolePermission{}).Error
}

func (r *roleRepository) GetRolePermissions(roleID uuid.UUID) ([]model.Permission, error) {
	var permissions []model.Permission
	err := r.db.Joins("JOIN role_permissions ON role_permissions.permission_id = permissions.id").
		Where("role_permissions.role_id = ?", roleID).
		Find(&permissions).Error
	if err != nil {
		return nil, err
	}
	return permissions, nil
}

// PermissionRepository 权限仓储接口
type PermissionRepository interface {
	Create(permission *model.Permission) error
	GetByID(id uuid.UUID) (*model.Permission, error)
	GetByResourceAction(resource, action string) (*model.Permission, error)
	List(page, pageSize int) ([]model.Permission, int64, error)
}

type permissionRepository struct {
	db *gorm.DB
}

func NewPermissionRepository(db *gorm.DB) PermissionRepository {
	return &permissionRepository{db: db}
}

func (r *permissionRepository) Create(permission *model.Permission) error {
	return r.db.Create(permission).Error
}

func (r *permissionRepository) GetByID(id uuid.UUID) (*model.Permission, error) {
	var permission model.Permission
	err := r.db.Where("id = ?", id).First(&permission).Error
	if err != nil {
		return nil, err
	}
	return &permission, nil
}

func (r *permissionRepository) GetByResourceAction(resource, action string) (*model.Permission, error) {
	var permission model.Permission
	err := r.db.Where("resource = ? AND action = ?", resource, action).First(&permission).Error
	if err != nil {
		return nil, err
	}
	return &permission, nil
}

func (r *permissionRepository) List(page, pageSize int) ([]model.Permission, int64, error) {
	var permissions []model.Permission
	var total int64

	r.db.Model(&model.Permission{}).Count(&total)

	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Order("resource, action").Find(&permissions).Error
	if err != nil {
		return nil, 0, err
	}

	return permissions, total, nil
}
