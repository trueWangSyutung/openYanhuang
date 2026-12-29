package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/cache"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/realtime"
	"github.com/yanhuang/yanhuang/internal/repository"
	"gorm.io/gorm"
)

// EnvironmentService 环境实体与跨环境同步服务接口
type EnvironmentService interface {
	Create(environment *model.Environment) (*model.Environment, error)
	GetByID(id uuid.UUID) (*model.Environment, error)
	Update(id uuid.UUID, name, code, description string, sort int, status string) (*model.Environment, error)
	Delete(id uuid.UUID) error
	ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.Environment, int64, error)
	Sync(sourceProjectID uuid.UUID, sourceEnvironment, targetEnvironment string, configItemIDs []uuid.UUID, userID uuid.UUID) (*EnvironmentSyncResult, error)
	PreviewSync(projectID uuid.UUID, sourceEnvironment, targetEnvironment string, configItemIDs []uuid.UUID) (*EnvironmentSyncPlan, error)
	SyncWithOptions(projectID uuid.UUID, sourceEnvironment, targetEnvironment string, configItemIDs []uuid.UUID, userID uuid.UUID, force bool) (*EnvironmentSyncResult, error)
	ListSyncRecords(projectID uuid.UUID, page, pageSize int) ([]model.EnvironmentSyncRecord, int64, error)
	GetSyncRecord(syncRecordID uuid.UUID) (*model.EnvironmentSyncRecord, error)
	RollbackSync(syncRecordID, userID uuid.UUID) (*EnvironmentSyncResult, error)
}

type EnvironmentSyncResult struct {
	SourceEnvironment string    `json:"source_environment"`
	TargetEnvironment string    `json:"target_environment"`
	Created           int       `json:"created"`
	Updated           int       `json:"updated"`
	SyncID            uuid.UUID `json:"sync_id"`
}

type environmentService struct {
	repo  *repository.Repository
	cache *cache.Cache
	hub   *realtime.Hub
}

func NewEnvironmentService(repo *repository.Repository, c *cache.Cache, hub *realtime.Hub) EnvironmentService {
	return &environmentService{repo: repo, cache: c, hub: hub}
}

func (s *environmentService) Create(environment *model.Environment) (*model.Environment, error) {
	if _, err := s.repo.Project.GetByID(environment.ProjectID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if _, err := s.repo.Environment.GetByCode(environment.ProjectID, environment.Code); err == nil {
		return nil, ErrCodeAlreadyExists
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if environment.Status == "" {
		environment.Status = "active"
	}
	if environment.Sort == 0 {
		environment.Sort = int(time.Now().Unix() % 1000)
	}
	if err := s.repo.Environment.Create(environment); err != nil {
		return nil, err
	}
	return environment, nil
}

func (s *environmentService) GetByID(id uuid.UUID) (*model.Environment, error) {
	return s.repo.Environment.GetByID(id)
}

func (s *environmentService) Update(id uuid.UUID, name, code, description string, sort int, status string) (*model.Environment, error) {
	environment, err := s.repo.Environment.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if code == "" {
		code = environment.Code
	}
	other, err := s.repo.Environment.GetByCode(environment.ProjectID, code)
	if err == nil && other.ID != environment.ID {
		return nil, ErrCodeAlreadyExists
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if status != "" {
		environment.Status = status
	}
	environment.Name = name
	environment.Code = code
	environment.Description = description
	environment.Sort = sort
	if err := s.repo.Environment.Update(environment); err != nil {
		return nil, err
	}
	return environment, nil
}

func (s *environmentService) Delete(id uuid.UUID) error {
	environment, err := s.repo.Environment.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	if environment.IsDefault {
		return fmt.Errorf("%w: default environment cannot be deleted", ErrInvalidStatus)
	}
	return s.repo.Environment.Delete(id)
}

func (s *environmentService) ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.Environment, int64, error) {
	return s.repo.Environment.List(projectID, page, pageSize)
}

func (s *environmentService) Sync(sourceProjectID uuid.UUID, sourceEnvironment, targetEnvironment string, configItemIDs []uuid.UUID, userID uuid.UUID) (*EnvironmentSyncResult, error) {
	return s.SyncWithOptions(sourceProjectID, sourceEnvironment, targetEnvironment, configItemIDs, userID, false)
}

func (s *environmentService) invalidateSourceAndTargetCaches(projectID uuid.UUID) {
	groups, _, err := s.repo.ConfigGroup.ListByProject(projectID, 1, 100)
	if err != nil {
		return
	}
	for _, group := range groups {
		invalidateGroupConfig(s.cache, group.ID)
	}
}
