package repository

import (
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// UserRepository 用户仓储接口
type UserRepository interface {
	Create(user *model.User) error
	GetByID(id uuid.UUID) (*model.User, error)
	GetByUsername(username string) (*model.User, error)
	GetByEmail(email string) (*model.User, error)
	Update(user *model.User) error
	Delete(id uuid.UUID) error
	List(page, pageSize int) ([]model.User, int64, error)
	AddRole(userID, roleID uuid.UUID, projectID *uuid.UUID) error
	RemoveRole(userID, roleID uuid.UUID, projectID *uuid.UUID) error
	RemoveAllRoles(userID uuid.UUID) error
	GetUserRoles(userID uuid.UUID) ([]model.Role, error)
	CountByRole(code string) (int64, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

func (r *userRepository) GetByID(id uuid.UUID) (*model.User, error) {
	var user model.User
	err := r.db.Where("id = ?", id).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, r.attachRoles(&user)
}

func (r *userRepository) GetByUsername(username string) (*model.User, error) {
	var user model.User
	err := r.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, r.attachRoles(&user)
}

func (r *userRepository) GetByEmail(email string) (*model.User, error) {
	var user model.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, r.attachRoles(&user)
}

func (r *userRepository) attachRoles(user *model.User) error {
	type assignment struct {
		model.Role
		ProjectID *uuid.UUID
	}
	var assignments []assignment
	err := r.db.Table("user_roles").
		Select("roles.*, user_roles.project_id").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ? AND roles.deleted_at IS NULL", user.ID).
		Find(&assignments).Error
	if err != nil {
		return err
	}
	if len(assignments) == 0 {
		user.Roles = nil
		return nil
	}

	roleIDs := make([]uuid.UUID, 0, len(assignments))
	seen := make(map[uuid.UUID]bool, len(assignments))
	for _, assignment := range assignments {
		if !seen[assignment.ID] {
			roleIDs = append(roleIDs, assignment.ID)
			seen[assignment.ID] = true
		}
	}
	var roles []model.Role
	if err := r.db.Preload("Permissions").Where("id IN ?", roleIDs).Find(&roles).Error; err != nil {
		return err
	}
	permissionsByRole := make(map[uuid.UUID][]model.Permission, len(roles))
	for _, role := range roles {
		permissionsByRole[role.ID] = role.Permissions
	}
	user.Roles = make([]model.Role, 0, len(assignments))
	for _, assignment := range assignments {
		role := assignment.Role
		role.ProjectID = assignment.ProjectID
		role.Permissions = permissionsByRole[role.ID]
		user.Roles = append(user.Roles, role)
	}
	return nil
}

func (r *userRepository) Update(user *model.User) error {
	return r.db.Save(user).Error
}

func (r *userRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.User{}, id).Error
}

func (r *userRepository) List(page, pageSize int) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	r.db.Model(&model.User{}).Count(&total)

	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&users).Error
	if err != nil {
		return nil, 0, err
	}
	for i := range users {
		if err := r.attachRoles(&users[i]); err != nil {
			return nil, 0, err
		}
	}
	return users, total, nil
}

func (r *userRepository) AddRole(userID, roleID uuid.UUID, projectID *uuid.UUID) error {
	userRole := model.UserRole{
		UserID:    userID,
		RoleID:    roleID,
		ProjectID: projectID,
	}
	return r.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&userRole).Error
}

func (r *userRepository) RemoveRole(userID, roleID uuid.UUID, projectID *uuid.UUID) error {
	query := r.db.Where("user_id = ? AND role_id = ?", userID, roleID)
	if projectID == nil {
		query = query.Where("project_id IS NULL")
	} else {
		query = query.Where("project_id = ?", *projectID)
	}
	return query.Delete(&model.UserRole{}).Error
}

func (r *userRepository) RemoveAllRoles(userID uuid.UUID) error {
	return r.db.Where("user_id = ?", userID).Delete(&model.UserRole{}).Error
}

func (r *userRepository) GetUserRoles(userID uuid.UUID) ([]model.Role, error) {
	var roles []model.Role
	err := r.db.Joins("JOIN user_roles ON user_roles.role_id = roles.id").
		Where("user_roles.user_id = ?", userID).
		Find(&roles).Error
	if err != nil {
		return nil, err
	}
	return roles, nil
}

func (r *userRepository) CountByRole(code string) (int64, error) {
	var count int64
	err := r.db.Table("users").
		Joins("JOIN user_roles ON user_roles.user_id = users.id").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("roles.code = ? AND users.deleted_at IS NULL AND users.status = ?", code, "active").
		Distinct("users.id").
		Count(&count).Error
	return count, err
}
