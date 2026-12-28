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
}

type EnvironmentSyncResult struct {
	SourceEnvironment string `json:"source_environment"`
	TargetEnvironment string `json:"target_environment"`
	Created           int    `json:"created"`
	Updated           int    `json:"updated"`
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
	if sourceEnvironment == "" || targetEnvironment == "" {
		return nil, fmt.Errorf("%w: source_environment and target_environment are required", ErrInvalidParam)
	}
	if sourceEnvironment == targetEnvironment {
		return nil, fmt.Errorf("%w: source and target environment cannot be identical", ErrInvalidParam)
	}
	if _, err := s.repo.Environment.GetByCode(sourceProjectID, sourceEnvironment); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("%w: source environment does not exist", ErrNotFound)
		}
		return nil, err
	}
	if _, err := s.repo.Environment.GetByCode(sourceProjectID, targetEnvironment); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("%w: target environment does not exist", ErrNotFound)
		}
		return nil, err
	}
	strategies, _, err := s.repo.ReleaseStrategy.ListByProject(sourceProjectID, 1, 500)
	if err != nil {
		return nil, err
	}
	var sourceItems []model.ConfigItem
	for _, strategy := range strategies {
		if strategy.Environment != sourceEnvironment {
			continue
		}
		items, _, err := s.repo.ConfigItem.ListByGroup(strategy.ConfigGroupID, 1, 500)
		if err != nil {
			return nil, err
		}
		sourceItems = append(sourceItems, items...)
	}
	if len(configItemIDs) > 0 {
		selected := make(map[uuid.UUID]bool, len(configItemIDs))
		for _, id := range configItemIDs {
			selected[id] = true
		}
		filtered := make([]model.ConfigItem, 0, len(sourceItems))
		for _, item := range sourceItems {
			if selected[item.ID] {
				filtered = append(filtered, item)
			}
		}
		sourceItems = filtered
	}
	if len(sourceItems) == 0 {
		return nil, fmt.Errorf("%w: no config items found in source environment", ErrNotFound)
	}

	result := &EnvironmentSyncResult{SourceEnvironment: sourceEnvironment, TargetEnvironment: targetEnvironment}
	err = s.repo.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.New(tx)
		for _, item := range sourceItems {
			existing, err := txRepo.ConfigItem.GetByKey(sourceProjectID, item.Key)
			if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			if existing == nil {
				copy := item
				copy.ID = uuid.Nil
				copy.CreatedAt = time.Time{}
				copy.UpdatedAt = time.Time{}
				copy.DeletedAt = gorm.DeletedAt{}
				copy.Status = "published"
				if err := txRepo.ConfigItem.Create(&copy); err != nil {
					return err
				}
				existing = &copy
				result.Created++
			} else {
				existing.DefaultValue = item.DefaultValue
				existing.ValueType = item.ValueType
				existing.Status = "published"
				existing.Constraints = item.Constraints
				if err := txRepo.ConfigItem.Update(existing); err != nil {
					return err
				}
				result.Updated++
			}
			versionNumber, err := txRepo.ConfigVersion.GetVersionNumber(existing.ID)
			if err != nil {
				return err
			}
			if err := txRepo.ConfigVersion.Create(&model.ConfigVersion{
				ConfigItemID:  existing.ID,
				VersionNumber: versionNumber + 1,
				Value:         item.DefaultValue,
				ChangeType:    "env_sync",
				ChangeDiff:    model.JSON{"source_environment": sourceEnvironment},
				PublishedBy:   userID,
				PublishedAt:   time.Now(),
			}); err != nil {
				return err
			}
		}

		for _, strategy := range strategies {
			if strategy.Environment != sourceEnvironment {
				continue
			}
			var targetStrategy model.ReleaseStrategy
			err := tx.Where("project_id = ? AND config_group_id = ? AND environment = ? AND name = ?", sourceProjectID, strategy.ConfigGroupID, targetEnvironment, strategy.Name).First(&targetStrategy).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				targetStrategy = strategy
				targetStrategy.ID = uuid.Nil
				targetStrategy.CreatedAt = time.Time{}
				targetStrategy.UpdatedAt = time.Time{}
				targetStrategy.DeletedAt = gorm.DeletedAt{}
				targetStrategy.Environment = targetEnvironment
				targetStrategy.Conditions = append([]model.StrategyCondition(nil), strategy.Conditions...)
				targetStrategy.Overrides = append([]model.StrategyOverride(nil), strategy.Overrides...)
				targetStrategy.Whitelists = append([]model.Whitelist(nil), strategy.Whitelists...)
				if err := tx.Create(&targetStrategy).Error; err != nil {
					return err
				}
			} else if err != nil {
				return err
			} else {
				targetStrategy.RolloutPercentage = strategy.RolloutPercentage
				targetStrategy.Priority = strategy.Priority
				targetStrategy.Enabled = strategy.Enabled
				if err := tx.Save(&targetStrategy).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateSourceAndTargetCaches(sourceProjectID)
	return result, nil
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
