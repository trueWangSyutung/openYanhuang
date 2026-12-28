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

// ExperimentUpdateInput 实验更新参数
type ExperimentUpdateInput struct {
	Name          string
	Description   string
	Hypothesis    string
	Environment   string
	ConfigGroupID *uuid.UUID
	Variants      []model.Variant
	Targeting     []model.ExperimentTargeting
	Metrics       []model.ExperimentMetric
}

// ExperimentService 实验服务接口
type ExperimentService interface {
	Create(experiment *model.Experiment) (*model.Experiment, error)
	GetByID(id uuid.UUID) (*model.Experiment, error)
	Update(id uuid.UUID, input *ExperimentUpdateInput) (*model.Experiment, error)
	Delete(id uuid.UUID) error
	ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.Experiment, int64, error)
	ListByConfigGroup(configGroupID uuid.UUID, environment string) ([]model.Experiment, error)
	Start(id uuid.UUID) error
	Pause(id uuid.UUID) error
	Resume(id uuid.UUID) error
	Terminate(id uuid.UUID) error
	Conclude(id uuid.UUID, winningVariantID uuid.UUID) error
	CountRunning() (int64, error)
}

type experimentService struct {
	repo  *repository.Repository
	cache *cache.Cache
	hub   *realtime.Hub
}

func NewExperimentService(repo *repository.Repository, c *cache.Cache, hub *realtime.Hub) ExperimentService {
	return &experimentService{repo: repo, cache: c, hub: hub}
}

func (s *experimentService) notifyGroupChange(projectID, groupID uuid.UUID) {
	invalidateGroupConfig(s.cache, groupID)
	groupCode := ""
	if group, err := s.repo.ConfigGroup.GetByID(groupID); err == nil {
		groupCode = group.Code
	}
	notifyConfigChange(s.hub, projectID, groupCode, 0, nil)
}

func validateExperimentVariants(variants []model.Variant) error {
	if len(variants) < 2 {
		return fmt.Errorf("%w: experiment requires at least 2 variants", ErrInvalidParam)
	}
	totalWeight := 0
	for i := range variants {
		if variants[i].Name == "" {
			return fmt.Errorf("%w: variant name is required", ErrInvalidParam)
		}
		if variants[i].TrafficWeight < 0 {
			return fmt.Errorf("%w: traffic_weight must be non-negative", ErrInvalidParam)
		}
		if variants[i].ConfigValues == nil {
			variants[i].ConfigValues = model.JSON{}
		}
		totalWeight += variants[i].TrafficWeight
	}
	if totalWeight != 100 {
		return fmt.Errorf("%w: traffic weights must sum to 100", ErrInvalidParam)
	}
	return nil
}

func (s *experimentService) Create(experiment *model.Experiment) (*model.Experiment, error) {
	group, err := s.repo.ConfigGroup.GetByID(experiment.ConfigGroupID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if group.ProjectID != experiment.ProjectID {
		return nil, fmt.Errorf("%w: config group does not belong to project", ErrInvalidParam)
	}

	if err := validateExperimentVariants(experiment.Variants); err != nil {
		return nil, err
	}

	experiment.Status = "draft"
	experiment.HashSalt = generateRandomKey(32)

	if err := s.repo.Experiment.Create(experiment); err != nil {
		return nil, err
	}
	s.notifyGroupChange(experiment.ProjectID, experiment.ConfigGroupID)

	return experiment, nil
}

func (s *experimentService) GetByID(id uuid.UUID) (*model.Experiment, error) {
	return s.repo.Experiment.GetByID(id)
}

func (s *experimentService) Update(id uuid.UUID, input *ExperimentUpdateInput) (*model.Experiment, error) {
	existing, err := s.repo.Experiment.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	// 只允许draft状态的实验修改
	if existing.Status != "draft" {
		return nil, ErrInvalidStatus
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

	if input.Variants != nil {
		if err := validateExperimentVariants(input.Variants); err != nil {
			return nil, err
		}
	}

	err = s.repo.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.New(tx)
		fields := map[string]interface{}{
			"name":            input.Name,
			"description":     input.Description,
			"hypothesis":      input.Hypothesis,
			"environment":     input.Environment,
			"config_group_id": groupID,
		}
		if err := txRepo.Experiment.UpdateFields(id, fields); err != nil {
			return err
		}
		if input.Variants != nil {
			if err := txRepo.Experiment.ReplaceVariants(id, input.Variants); err != nil {
				return err
			}
		}
		if input.Targeting != nil {
			if err := txRepo.Experiment.ReplaceTargeting(id, input.Targeting); err != nil {
				return err
			}
		}
		if input.Metrics != nil {
			if err := txRepo.Experiment.ReplaceMetrics(id, input.Metrics); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.notifyGroupChange(existing.ProjectID, existing.ConfigGroupID)
	if groupID != existing.ConfigGroupID {
		s.notifyGroupChange(existing.ProjectID, groupID)
	}

	return s.repo.Experiment.GetByID(id)
}

func (s *experimentService) Delete(id uuid.UUID) error {
	existing, err := s.repo.Experiment.GetByID(id)
	if err != nil {
		return ErrNotFound
	}

	// 只允许draft状态的实验删除
	if existing.Status != "draft" {
		return ErrInvalidStatus
	}

	if err := s.repo.Experiment.Delete(id); err != nil {
		return err
	}
	s.notifyGroupChange(existing.ProjectID, existing.ConfigGroupID)
	return nil
}

func (s *experimentService) ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.Experiment, int64, error) {
	return s.repo.Experiment.ListByProject(projectID, page, pageSize)
}

func (s *experimentService) ListByConfigGroup(configGroupID uuid.UUID, environment string) ([]model.Experiment, error) {
	return s.repo.Experiment.ListByConfigGroup(configGroupID, environment)
}

func (s *experimentService) Start(id uuid.UUID) error {
	experiment, err := s.repo.Experiment.GetByID(id)
	if err != nil {
		return ErrNotFound
	}

	// 只允许draft、ready或paused状态的实验启动
	if experiment.Status != "draft" && experiment.Status != "ready" && experiment.Status != "paused" {
		return ErrInvalidStatus
	}

	fields := map[string]interface{}{"status": "running"}
	if experiment.StartTime == nil {
		now := time.Now()
		fields["start_time"] = now
	}
	if err := s.repo.Experiment.UpdateFields(id, fields); err != nil {
		return err
	}
	s.notifyGroupChange(experiment.ProjectID, experiment.ConfigGroupID)
	return nil
}

func (s *experimentService) Pause(id uuid.UUID) error {
	experiment, err := s.repo.Experiment.GetByID(id)
	if err != nil {
		return ErrNotFound
	}

	// 只允许running状态的实验暂停
	if experiment.Status != "running" {
		return ErrInvalidStatus
	}

	if err := s.repo.Experiment.UpdateFields(id, map[string]interface{}{"status": "paused"}); err != nil {
		return err
	}
	s.notifyGroupChange(experiment.ProjectID, experiment.ConfigGroupID)
	return nil
}

func (s *experimentService) Resume(id uuid.UUID) error {
	experiment, err := s.repo.Experiment.GetByID(id)
	if err != nil {
		return ErrNotFound
	}

	// 只允许paused状态的实验恢复
	if experiment.Status != "paused" {
		return ErrInvalidStatus
	}

	if err := s.repo.Experiment.UpdateFields(id, map[string]interface{}{"status": "running"}); err != nil {
		return err
	}
	s.notifyGroupChange(experiment.ProjectID, experiment.ConfigGroupID)
	return nil
}

func (s *experimentService) Terminate(id uuid.UUID) error {
	experiment, err := s.repo.Experiment.GetByID(id)
	if err != nil {
		return ErrNotFound
	}

	// 只允许running或paused状态的实验终止
	if experiment.Status != "running" && experiment.Status != "paused" {
		return ErrInvalidStatus
	}

	if err := s.repo.Experiment.UpdateFields(id, map[string]interface{}{"status": "terminated"}); err != nil {
		return err
	}
	s.notifyGroupChange(experiment.ProjectID, experiment.ConfigGroupID)
	return nil
}

func (s *experimentService) Conclude(id uuid.UUID, winningVariantID uuid.UUID) error {
	experiment, err := s.repo.Experiment.GetByID(id)
	if err != nil {
		return ErrNotFound
	}

	// 只允许running状态的实验结束
	if experiment.Status != "running" {
		return ErrInvalidStatus
	}

	// 验证winningVariantID是否属于该实验
	found := false
	for _, v := range experiment.Variants {
		if v.ID == winningVariantID {
			found = true
			break
		}
	}
	if !found {
		return ErrInvalidParam
	}

	if err := s.repo.Experiment.UpdateFields(id, map[string]interface{}{"status": "concluded"}); err != nil {
		return err
	}
	s.notifyGroupChange(experiment.ProjectID, experiment.ConfigGroupID)
	return nil
}

func (s *experimentService) CountRunning() (int64, error) {
	return s.repo.Experiment.CountRunning()
}
