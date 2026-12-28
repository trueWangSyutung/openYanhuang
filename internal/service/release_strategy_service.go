package service

import (
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/cache"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/realtime"
	"github.com/yanhuang/yanhuang/internal/repository"
	"gorm.io/gorm"
)

// ReleaseStrategyUpdateInput 放量策略更新参数
type ReleaseStrategyUpdateInput struct {
	Name              string
	ConfigGroupID     *uuid.UUID
	Environment       string
	Priority          int
	RolloutPercentage int
	HashSalt          string
	Enabled           *bool
	StartTime         *time.Time
	EndTime           *time.Time
	Conditions        []model.StrategyCondition
	Overrides         []model.StrategyOverride
	Whitelists        []model.Whitelist
}

// ReleaseStrategyService 放量策略服务接口
type ReleaseStrategyService interface {
	Create(strategy *model.ReleaseStrategy) (*model.ReleaseStrategy, error)
	GetByID(id uuid.UUID) (*model.ReleaseStrategy, error)
	Update(id uuid.UUID, input *ReleaseStrategyUpdateInput) (*model.ReleaseStrategy, error)
	Delete(id uuid.UUID) error
	ListByConfigGroup(configGroupID uuid.UUID, environment string) ([]model.ReleaseStrategy, error)
	ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.ReleaseStrategy, int64, error)
}

type releaseStrategyService struct {
	repo  *repository.Repository
	cache *cache.Cache
	hub   *realtime.Hub
}

func NewReleaseStrategyService(repo *repository.Repository, c *cache.Cache, hub *realtime.Hub) ReleaseStrategyService {
	return &releaseStrategyService{repo: repo, cache: c, hub: hub}
}

func (s *releaseStrategyService) validateIPConditions(projectID uuid.UUID, conditions []model.StrategyCondition, whitelists []model.Whitelist) error {
	for _, condition := range conditions {
		if condition.Dimension == "ip_group" {
			for _, code := range condition.Values {
				if _, err := s.repo.IPGroup.GetByCode(projectID, code); err != nil {
					return err
				}
			}
		}
	}
	for _, whitelist := range whitelists {
		switch whitelist.Type {
		case "ip_cidr":
			for _, value := range whitelist.Values {
				if _, _, err := net.ParseCIDR(normalizeCIDR(value)); err != nil {
					return fmt.Errorf("%w: invalid CIDR %q", ErrInvalidParam, value)
				}
			}
		case "ip_group":
			for _, code := range whitelist.Values {
				if _, err := s.repo.IPGroup.GetByCode(projectID, code); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func validateRollout(percentage int) error {
	if percentage < 0 || percentage > 100 {
		return fmt.Errorf("%w: rollout_percentage must be between 0 and 100", ErrInvalidParam)
	}
	return nil
}

func (s *releaseStrategyService) Create(strategy *model.ReleaseStrategy) (*model.ReleaseStrategy, error) {
	group, err := s.repo.ConfigGroup.GetByID(strategy.ConfigGroupID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if group.ProjectID != strategy.ProjectID {
		return nil, fmt.Errorf("%w: config group does not belong to project", ErrInvalidParam)
	}
	if err := validateRollout(strategy.RolloutPercentage); err != nil {
		return nil, err
	}
	if err := s.validateIPConditions(strategy.ProjectID, strategy.Conditions, strategy.Whitelists); err != nil {
		return nil, err
	}
	if strategy.HashSalt == "" {
		strategy.HashSalt = generateRandomKey(32)
	}

	if err := s.repo.ReleaseStrategy.Create(strategy); err != nil {
		return nil, err
	}
	invalidateGroupConfig(s.cache, strategy.ConfigGroupID)
	notifyConfigChange(s.hub, strategy.ProjectID, group.Code, 0, nil)

	return strategy, nil
}

func (s *releaseStrategyService) GetByID(id uuid.UUID) (*model.ReleaseStrategy, error) {
	return s.repo.ReleaseStrategy.GetByID(id)
}

func (s *releaseStrategyService) Update(id uuid.UUID, input *ReleaseStrategyUpdateInput) (*model.ReleaseStrategy, error) {
	existing, err := s.repo.ReleaseStrategy.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	groupID := existing.ConfigGroupID
	if input.ConfigGroupID != nil {
		groupID = *input.ConfigGroupID
	}
	group, err := s.repo.ConfigGroup.GetByID(groupID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if group.ProjectID != existing.ProjectID {
		return nil, fmt.Errorf("%w: config group does not belong to project", ErrInvalidParam)
	}
	if err := validateRollout(input.RolloutPercentage); err != nil {
		return nil, err
	}
	if err := s.validateIPConditions(existing.ProjectID, input.Conditions, input.Whitelists); err != nil {
		return nil, err
	}

	hashSalt := input.HashSalt
	if hashSalt == "" {
		hashSalt = existing.HashSalt
	}
	enabled := existing.Enabled
	if input.Enabled != nil {
		enabled = *input.Enabled
	}

	err = s.repo.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.New(tx)
		fields := map[string]interface{}{
			"name":               input.Name,
			"config_group_id":    groupID,
			"environment":        input.Environment,
			"priority":           input.Priority,
			"rollout_percentage": input.RolloutPercentage,
			"hash_salt":          hashSalt,
			"enabled":            enabled,
			"start_time":         input.StartTime,
			"end_time":           input.EndTime,
		}
		if err := txRepo.ReleaseStrategy.UpdateFields(id, fields); err != nil {
			return err
		}
		if input.Conditions != nil {
			if err := txRepo.ReleaseStrategy.ReplaceConditions(id, input.Conditions); err != nil {
				return err
			}
		}
		if input.Overrides != nil {
			if err := txRepo.ReleaseStrategy.ReplaceOverrides(id, input.Overrides); err != nil {
				return err
			}
		}
		if input.Whitelists != nil {
			if err := txRepo.ReleaseStrategy.ReplaceWhitelists(id, input.Whitelists); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	invalidateGroupConfig(s.cache, existing.ConfigGroupID)
	if groupID != existing.ConfigGroupID {
		invalidateGroupConfig(s.cache, groupID)
	}
	notifyConfigChange(s.hub, existing.ProjectID, group.Code, 0, nil)

	return s.repo.ReleaseStrategy.GetByID(id)
}

func (s *releaseStrategyService) Delete(id uuid.UUID) error {
	strategy, err := s.repo.ReleaseStrategy.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	if err := s.repo.ReleaseStrategy.Delete(id); err != nil {
		return err
	}
	invalidateGroupConfig(s.cache, strategy.ConfigGroupID)
	groupCode := ""
	if group, err := s.repo.ConfigGroup.GetByID(strategy.ConfigGroupID); err == nil {
		groupCode = group.Code
	}
	notifyConfigChange(s.hub, strategy.ProjectID, groupCode, 0, nil)
	return nil
}

func (s *releaseStrategyService) ListByConfigGroup(configGroupID uuid.UUID, environment string) ([]model.ReleaseStrategy, error) {
	return s.repo.ReleaseStrategy.ListByConfigGroup(configGroupID, environment)
}

func (s *releaseStrategyService) ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.ReleaseStrategy, int64, error) {
	return s.repo.ReleaseStrategy.ListByProject(projectID, page, pageSize)
}
