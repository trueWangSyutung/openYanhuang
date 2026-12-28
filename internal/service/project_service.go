package service

import (
	"errors"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/cache"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/realtime"
	"github.com/yanhuang/yanhuang/internal/repository"
	"gorm.io/gorm"
)

// ProjectService 项目服务接口
type ProjectService interface {
	Create(name, code, description string) (*model.Project, error)
	GetByID(id uuid.UUID) (*model.Project, error)
	GetByCode(code string) (*model.Project, error)
	Update(id uuid.UUID, name, description string) (*model.Project, error)
	Delete(id uuid.UUID) error
	List(page, pageSize int) ([]model.Project, int64, error)
}

type projectService struct {
	repo  *repository.Repository
	cache *cache.Cache
	hub   *realtime.Hub
}

func NewProjectService(repo *repository.Repository, c *cache.Cache, hub *realtime.Hub) ProjectService {
	return &projectService{repo: repo, cache: c, hub: hub}
}

func (s *projectService) Create(name, code, description string) (*model.Project, error) {
	// 检查code是否已存在
	if _, err := s.repo.Project.GetByCode(code); err == nil {
		return nil, ErrCodeAlreadyExists
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	project := &model.Project{
		Name:        name,
		Code:        code,
		Description: description,
	}

	if err := s.repo.Project.Create(project); err != nil {
		return nil, err
	}

	return project, nil
}

func (s *projectService) GetByID(id uuid.UUID) (*model.Project, error) {
	return s.repo.Project.GetByID(id)
}

func (s *projectService) GetByCode(code string) (*model.Project, error) {
	return s.repo.Project.GetByCode(code)
}

func (s *projectService) Update(id uuid.UUID, name, description string) (*model.Project, error) {
	project, err := s.repo.Project.GetByID(id)
	if err != nil {
		return nil, ErrNotFound
	}

	project.Name = name
	project.Description = description

	if err := s.repo.Project.Update(project); err != nil {
		return nil, err
	}

	return project, nil
}

func (s *projectService) Delete(id uuid.UUID) error {
	var groupIDs []uuid.UUID
	err := s.repo.Transaction(func(tx *gorm.DB) error {
		var project model.Project
		if err := tx.Where("id = ?", id).First(&project).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}
		if err := tx.Model(&model.ConfigGroup{}).Where("project_id = ?", id).Pluck("id", &groupIDs).Error; err != nil {
			return err
		}

		itemIDs := tx.Model(&model.ConfigItem{}).Select("id").Where("project_id = ?", id)
		if err := tx.Where("config_item_id IN (?)", itemIDs).Delete(&model.ConfigVersion{}).Error; err != nil {
			return err
		}

		strategyIDs := tx.Model(&model.ReleaseStrategy{}).Select("id").Where("project_id = ?", id)
		if err := tx.Where("strategy_id IN (?)", strategyIDs).Delete(&model.StrategyCondition{}).Error; err != nil {
			return err
		}
		if err := tx.Where("strategy_id IN (?)", strategyIDs).Delete(&model.StrategyOverride{}).Error; err != nil {
			return err
		}
		if err := tx.Where("strategy_id IN (?)", strategyIDs).Delete(&model.Whitelist{}).Error; err != nil {
			return err
		}

		experimentIDs := tx.Model(&model.Experiment{}).Select("id").Where("project_id = ?", id)
		if err := tx.Where("experiment_id IN (?)", experimentIDs).Delete(&model.Variant{}).Error; err != nil {
			return err
		}
		if err := tx.Where("experiment_id IN (?)", experimentIDs).Delete(&model.ExperimentTargeting{}).Error; err != nil {
			return err
		}
		if err := tx.Where("experiment_id IN (?)", experimentIDs).Delete(&model.ExperimentMetric{}).Error; err != nil {
			return err
		}

		ticketIDs := tx.Model(&model.ApprovalTicket{}).Select("id").Where("project_id = ?", id)
		if err := tx.Where("ticket_id IN (?)", ticketIDs).Delete(&model.ApprovalRecord{}).Error; err != nil {
			return err
		}

		if err := tx.Where("project_id = ?", id).Delete(&model.ConfigItem{}).Error; err != nil {
			return err
		}
		if err := tx.Where("project_id = ?", id).Delete(&model.ReleaseStrategy{}).Error; err != nil {
			return err
		}
		if err := tx.Where("project_id = ?", id).Delete(&model.Experiment{}).Error; err != nil {
			return err
		}
		if err := tx.Where("project_id = ?", id).Delete(&model.ConfigGroup{}).Error; err != nil {
			return err
		}
		if err := tx.Where("project_id = ?", id).Delete(&model.ApprovalTicket{}).Error; err != nil {
			return err
		}
		if err := tx.Where("project_id = ?", id).Delete(&model.App{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Project{}, id).Error
	})
	if err != nil {
		return err
	}
	invalidateProjectCache(s.cache, id, groupIDs...)
	notifyConfigChange(s.hub, id, "", 0, nil)
	return nil
}

func (s *projectService) List(page, pageSize int) ([]model.Project, int64, error) {
	return s.repo.Project.List(page, pageSize)
}
