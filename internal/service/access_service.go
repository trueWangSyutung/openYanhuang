package service

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/repository"
	"gorm.io/gorm"
)

// AccessService 跨项目资源归属与项目级权限校验服务接口
type AccessService interface {
	EnsureProject(user *model.User, projectID uuid.UUID, resource, action string) error
	ProjectIDForResource(tx *gorm.DB, table string, id uuid.UUID) (uuid.UUID, error)
}

type accessService struct {
	repo *repository.Repository
}

func NewAccessService(repo *repository.Repository) AccessService {
	return &accessService{repo: repo}
}

func (s *accessService) EnsureProject(user *model.User, projectID uuid.UUID, resource, action string) error {
	if user == nil {
		return ErrUnauthorized
	}
	if projectID == uuid.Nil {
		return fmt.Errorf("%w: project_id is required", ErrInvalidParam)
	}
	if _, err := s.repo.Project.GetByID(projectID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	for _, role := range user.Roles {
		if role.Code == "super_admin" {
			return nil
		}
		hasAction := false
		for _, permission := range role.Permissions {
			if permission.Resource == "*" || (permission.Resource == resource && permission.Action == action) {
				hasAction = true
				break
			}
		}
		if hasAction && (role.ProjectID == nil || *role.ProjectID == projectID) {
			return nil
		}
	}
	return fmt.Errorf("%w: project access denied", ErrForbidden)
}

func (s *accessService) ProjectIDForResource(tx *gorm.DB, table string, id uuid.UUID) (uuid.UUID, error) {
	var projectID uuid.UUID
	err := tx.Table(table).Select("project_id").Where("id = ? AND deleted_at IS NULL", id).Scan(&projectID).Error
	return projectID, err
}
