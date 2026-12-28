package repository

import (
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"gorm.io/gorm"
)

// ReleaseStrategyRepository 放量策略仓储接口
type ReleaseStrategyRepository interface {
	Create(strategy *model.ReleaseStrategy) error
	GetByID(id uuid.UUID) (*model.ReleaseStrategy, error)
	Update(strategy *model.ReleaseStrategy) error
	UpdateFields(id uuid.UUID, fields map[string]interface{}) error
	ReplaceConditions(strategyID uuid.UUID, conditions []model.StrategyCondition) error
	ReplaceOverrides(strategyID uuid.UUID, overrides []model.StrategyOverride) error
	ReplaceWhitelists(strategyID uuid.UUID, whitelists []model.Whitelist) error
	Delete(id uuid.UUID) error
	ListByConfigGroup(configGroupID uuid.UUID, environment string) ([]model.ReleaseStrategy, error)
	ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.ReleaseStrategy, int64, error)
}

type releaseStrategyRepository struct {
	db *gorm.DB
}

func NewReleaseStrategyRepository(db *gorm.DB) ReleaseStrategyRepository {
	return &releaseStrategyRepository{db: db}
}

func (r *releaseStrategyRepository) Create(strategy *model.ReleaseStrategy) error {
	return r.db.Create(strategy).Error
}

func (r *releaseStrategyRepository) GetByID(id uuid.UUID) (*model.ReleaseStrategy, error) {
	var strategy model.ReleaseStrategy
	err := r.db.Preload("Conditions").Preload("Overrides").Preload("Whitelists").
		Where("id = ?", id).First(&strategy).Error
	if err != nil {
		return nil, err
	}
	return &strategy, nil
}

func (r *releaseStrategyRepository) Update(strategy *model.ReleaseStrategy) error {
	return r.db.Save(strategy).Error
}

func (r *releaseStrategyRepository) UpdateFields(id uuid.UUID, fields map[string]interface{}) error {
	return r.db.Model(&model.ReleaseStrategy{}).Where("id = ?", id).Updates(fields).Error
}

func (r *releaseStrategyRepository) ReplaceConditions(strategyID uuid.UUID, conditions []model.StrategyCondition) error {
	if err := r.db.Unscoped().Where("strategy_id = ?", strategyID).Delete(&model.StrategyCondition{}).Error; err != nil {
		return err
	}
	for i := range conditions {
		conditions[i].StrategyID = strategyID
	}
	if len(conditions) == 0 {
		return nil
	}
	return r.db.Create(&conditions).Error
}

func (r *releaseStrategyRepository) ReplaceOverrides(strategyID uuid.UUID, overrides []model.StrategyOverride) error {
	if err := r.db.Unscoped().Where("strategy_id = ?", strategyID).Delete(&model.StrategyOverride{}).Error; err != nil {
		return err
	}
	for i := range overrides {
		overrides[i].StrategyID = strategyID
	}
	if len(overrides) == 0 {
		return nil
	}
	return r.db.Create(&overrides).Error
}

func (r *releaseStrategyRepository) ReplaceWhitelists(strategyID uuid.UUID, whitelists []model.Whitelist) error {
	if err := r.db.Unscoped().Where("strategy_id = ?", strategyID).Delete(&model.Whitelist{}).Error; err != nil {
		return err
	}
	for i := range whitelists {
		whitelists[i].StrategyID = strategyID
	}
	if len(whitelists) == 0 {
		return nil
	}
	return r.db.Create(&whitelists).Error
}

func (r *releaseStrategyRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.ReleaseStrategy{}, id).Error
}

func (r *releaseStrategyRepository) ListByConfigGroup(configGroupID uuid.UUID, environment string) ([]model.ReleaseStrategy, error) {
	var strategies []model.ReleaseStrategy
	query := r.db.Preload("Conditions").Preload("Overrides").Preload("Whitelists").
		Where("config_group_id = ?", configGroupID)

	if environment != "" {
		query = query.Where("environment = ?", environment)
	}

	err := query.Order("priority DESC").Find(&strategies).Error
	if err != nil {
		return nil, err
	}
	return strategies, nil
}

func (r *releaseStrategyRepository) ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.ReleaseStrategy, int64, error) {
	var strategies []model.ReleaseStrategy
	var total int64

	query := r.db.Model(&model.ReleaseStrategy{}).Where("project_id = ?", projectID)
	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Preload("Conditions").Preload("Overrides").Preload("Whitelists").
		Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&strategies).Error
	if err != nil {
		return nil, 0, err
	}

	return strategies, total, nil
}
