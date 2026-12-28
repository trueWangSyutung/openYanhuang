package service

import (
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/cache"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/realtime"
	"github.com/yanhuang/yanhuang/internal/repository"
)

// ConfigGroupService 配置组合服务接口
type ConfigGroupService interface {
	Create(projectID uuid.UUID, name, code, description string, tags []string, ownerIDs []uuid.UUID) (*model.ConfigGroup, error)
	GetByID(id uuid.UUID) (*model.ConfigGroup, error)
	Update(id uuid.UUID, name, description string, tags []string, ownerIDs []uuid.UUID) (*model.ConfigGroup, error)
	Delete(id uuid.UUID) error
	ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.ConfigGroup, int64, error)
}

type configGroupService struct {
	repo  *repository.Repository
	cache *cache.Cache
	hub   *realtime.Hub
}

func NewConfigGroupService(repo *repository.Repository, c *cache.Cache, hub *realtime.Hub) ConfigGroupService {
	return &configGroupService{repo: repo, cache: c, hub: hub}
}

func (s *configGroupService) Create(projectID uuid.UUID, name, code, description string, tags []string, ownerIDs []uuid.UUID) (*model.ConfigGroup, error) {
	// 检查项目是否存在
	_, err := s.repo.Project.GetByID(projectID)
	if err != nil {
		return nil, ErrNotFound
	}

	// 检查code是否已存在
	_, err = s.repo.ConfigGroup.GetByCode(projectID, code)
	if err == nil {
		return nil, ErrCodeAlreadyExists
	}

	group := &model.ConfigGroup{
		ProjectID:   projectID,
		Name:        name,
		Code:        code,
		Description: description,
		Tags:        tags,
		OwnerIDs:    ownerIDs,
		Status:      "active",
	}

	if err := s.repo.ConfigGroup.Create(group); err != nil {
		return nil, err
	}
	invalidateProjectCache(s.cache, projectID)
	notifyConfigChange(s.hub, projectID, code, 0, nil)

	return group, nil
}

func (s *configGroupService) GetByID(id uuid.UUID) (*model.ConfigGroup, error) {
	return s.repo.ConfigGroup.GetByID(id)
}

func (s *configGroupService) Update(id uuid.UUID, name, description string, tags []string, ownerIDs []uuid.UUID) (*model.ConfigGroup, error) {
	group, err := s.repo.ConfigGroup.GetByID(id)
	if err != nil {
		return nil, ErrNotFound
	}

	group.Name = name
	group.Description = description
	group.Tags = tags
	group.OwnerIDs = ownerIDs

	if err := s.repo.ConfigGroup.Update(group); err != nil {
		return nil, err
	}
	invalidateProjectCache(s.cache, group.ProjectID)
	notifyConfigChange(s.hub, group.ProjectID, group.Code, 0, nil)

	return group, nil
}

func (s *configGroupService) Delete(id uuid.UUID) error {
	group, err := s.repo.ConfigGroup.GetByID(id)
	if err != nil {
		return ErrNotFound
	}
	if err := s.repo.ConfigGroup.Delete(id); err != nil {
		return err
	}
	invalidateProjectCache(s.cache, group.ProjectID, id)
	notifyConfigChange(s.hub, group.ProjectID, group.Code, 0, nil)
	return nil
}

func (s *configGroupService) ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.ConfigGroup, int64, error) {
	return s.repo.ConfigGroup.ListByProject(projectID, page, pageSize)
}
