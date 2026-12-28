package service

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/repository"
	"gorm.io/gorm"
)

var roleCodePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{1,31}$`)

// RoleService 角色与细粒度权限服务接口
type RoleService interface {
	ListPermissions(page, pageSize int) ([]model.Permission, int64, error)
	ListRoles(page, pageSize int) ([]model.Role, int64, error)
	CreateRole(actor *model.User, name, code, description string, permissions []string) (*model.Role, error)
	UpdateRole(actor *model.User, id uuid.UUID, name, description string, permissions []string) (*model.Role, error)
	DeleteRole(actor *model.User, id uuid.UUID) error
	AssignUserRoles(actor *model.User, userID uuid.UUID, assignments []UserRoleAssignment) (*model.User, error)
}

type UserRoleAssignment struct {
	RoleID    uuid.UUID
	ProjectID *uuid.UUID
}

type roleService struct {
	repo *repository.Repository
}

func NewRoleService(repo *repository.Repository) RoleService {
	return &roleService{repo: repo}
}

func (s *roleService) ListPermissions(page, pageSize int) ([]model.Permission, int64, error) {
	return s.repo.Permission.List(page, pageSize)
}

func (s *roleService) ListRoles(page, pageSize int) ([]model.Role, int64, error) {
	return s.repo.Role.List(page, pageSize)
}

func (s *roleService) CreateRole(actor *model.User, name, code, description string, permissions []string) (*model.Role, error) {
	if !roleCodePattern.MatchString(code) {
		return nil, fmt.Errorf("%w: role code must match ^[a-z][a-z0-9_]{1,31}$", ErrInvalidParam)
	}
	if _, err := s.repo.Role.GetByCode(code); err == nil {
		return nil, ErrCodeAlreadyExists
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err := s.ensureCanGrant(actor, permissions); err != nil {
		return nil, err
	}
	ids, err := s.resolvePermissionIDs(permissions)
	if err != nil {
		return nil, err
	}
	role := &model.Role{Name: name, Code: code, Description: description}
	err = s.repo.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.New(tx)
		if err := txRepo.Role.Create(role); err != nil {
			return err
		}
		for _, permissionID := range ids {
			if err := txRepo.Role.AddPermission(role.ID, permissionID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.repo.Role.GetByID(role.ID)
}

func (s *roleService) UpdateRole(actor *model.User, id uuid.UUID, name, description string, permissions []string) (*model.Role, error) {
	role, err := s.repo.Role.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if isSystemRole(role.Code) {
		return nil, fmt.Errorf("%w: system roles cannot be modified", ErrForbidden)
	}
	if err := s.ensureCanGrant(actor, permissions); err != nil {
		return nil, err
	}
	ids, err := s.resolvePermissionIDs(permissions)
	if err != nil {
		return nil, err
	}
	role.Name = name
	role.Description = description
	err = s.repo.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.New(tx)
		if err := txRepo.Role.Update(role); err != nil {
			return err
		}
		existing, err := txRepo.Role.GetRolePermissions(role.ID)
		if err != nil {
			return err
		}
		for _, permission := range existing {
			if err := txRepo.Role.RemovePermission(role.ID, permission.ID); err != nil {
				return err
			}
		}
		for _, permissionID := range ids {
			if err := txRepo.Role.AddPermission(role.ID, permissionID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.repo.Role.GetByID(role.ID)
}

func (s *roleService) DeleteRole(actor *model.User, id uuid.UUID) error {
	role, err := s.repo.Role.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	if isSystemRole(role.Code) {
		return fmt.Errorf("%w: system roles cannot be deleted", ErrForbidden)
	}
	_ = actor
	return s.repo.Role.Delete(id)
}

func (s *roleService) AssignUserRoles(actor *model.User, userID uuid.UUID, assignments []UserRoleAssignment) (*model.User, error) {
	if actor == nil {
		return nil, ErrUnauthorized
	}
	target, err := s.repo.User.GetByID(userID)
	if err != nil {
		return nil, ErrNotFound
	}
	roles, _, err := s.repo.Role.List(1, 500)
	if err != nil {
		return nil, err
	}
	roleByID := make(map[uuid.UUID]model.Role, len(roles))
	for _, role := range roles {
		roleByID[role.ID] = role
	}
	for _, assignment := range assignments {
		role, exists := roleByID[assignment.RoleID]
		if !exists {
			return nil, fmt.Errorf("%w: role does not exist", ErrInvalidParam)
		}
		if actor.ID != userID && !actorHasRole(actor, "super_admin") && role.Code == "super_admin" {
			return nil, fmt.Errorf("%w: only super_admin can assign super_admin", ErrForbidden)
		}
	}
	if actor.ID == userID && !actorHasRole(actor, "super_admin") {
		for _, assignment := range assignments {
			if role, ok := roleByID[assignment.RoleID]; ok && role.Code == "super_admin" {
				return nil, fmt.Errorf("%w: cannot change your own super_admin role", ErrForbidden)
			}
		}
	}
	if !containsSuperAdmin(assignments, roleByID) && actorHasRole(target, "super_admin") {
		count, err := s.repo.User.CountByRole("super_admin")
		if err != nil {
			return nil, err
		}
		if count <= 1 {
			return nil, fmt.Errorf("%w: cannot remove the last super_admin", ErrForbidden)
		}
	}

	err = s.repo.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.New(tx)
		if err := txRepo.User.RemoveAllRoles(userID); err != nil {
			return err
		}
		for _, assignment := range assignments {
			if err := txRepo.User.AddRole(userID, assignment.RoleID, assignment.ProjectID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.repo.User.GetByID(userID)
}

func (s *roleService) ensureCanGrant(actor *model.User, permissions []string) error {
	if actorHasRole(actor, "super_admin") {
		return nil
	}
	for _, item := range permissions {
		if item == "*:*" {
			return fmt.Errorf("%w: only super_admin can grant wildcard permissions", ErrForbidden)
		}
		resource, action, ok := splitPermission(item)
		if !ok {
			return fmt.Errorf("%w: invalid permission %q", ErrInvalidParam, item)
		}
		if !actorHasPermission(actor, resource, action) {
			return fmt.Errorf("%w: cannot grant permission %s", ErrForbidden, item)
		}
	}
	return nil
}

func (s *roleService) resolvePermissionIDs(permissions []string) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, 0, len(permissions))
	for _, item := range permissions {
		resource, action, ok := splitPermission(item)
		if !ok {
			return nil, fmt.Errorf("%w: invalid permission %q", ErrInvalidParam, item)
		}
		permission, err := s.repo.Permission.GetByResourceAction(resource, action)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, fmt.Errorf("%w: permission %s does not exist", ErrInvalidParam, item)
			}
			return nil, err
		}
		ids = append(ids, permission.ID)
	}
	return ids, nil
}

func splitPermission(value string) (string, string, bool) {
	for i := 0; i < len(value); i++ {
		if value[i] == ':' {
			return value[:i], value[i+1:], value[:i] != "" && value[i+1:] != ""
		}
	}
	return "", "", false
}

func actorHasRole(user *model.User, roleCode string) bool {
	for _, role := range user.Roles {
		if role.Code == roleCode {
			return true
		}
	}
	return false
}

func actorHasPermission(user *model.User, resource, action string) bool {
	for _, role := range user.Roles {
		for _, permission := range role.Permissions {
			if permission.Resource == "*" || (permission.Resource == resource && permission.Action == action) {
				return true
			}
		}
	}
	return false
}

func isSystemRole(code string) bool {
	switch code {
	case "super_admin", "admin", "config_manager", "developer", "auditor", "viewer":
		return true
	default:
		return false
	}
}

func containsSuperAdmin(assignments []UserRoleAssignment, roles map[uuid.UUID]model.Role) bool {
	for _, assignment := range assignments {
		if role, ok := roles[assignment.RoleID]; ok && role.Code == "super_admin" && assignment.ProjectID == nil {
			return true
		}
	}
	return false
}
