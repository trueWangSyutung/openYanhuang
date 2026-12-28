package repository

import (
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"gorm.io/gorm"
)

// ExperimentRepository 实验仓储接口
type ExperimentRepository interface {
	Create(experiment *model.Experiment) error
	GetByID(id uuid.UUID) (*model.Experiment, error)
	Update(experiment *model.Experiment) error
	UpdateFields(id uuid.UUID, fields map[string]interface{}) error
	ReplaceVariants(experimentID uuid.UUID, variants []model.Variant) error
	ReplaceTargeting(experimentID uuid.UUID, targeting []model.ExperimentTargeting) error
	ReplaceMetrics(experimentID uuid.UUID, metrics []model.ExperimentMetric) error
	Delete(id uuid.UUID) error
	ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.Experiment, int64, error)
	ListByConfigGroup(configGroupID uuid.UUID, environment string) ([]model.Experiment, error)
	CountRunning() (int64, error)
}

type experimentRepository struct {
	db *gorm.DB
}

func NewExperimentRepository(db *gorm.DB) ExperimentRepository {
	return &experimentRepository{db: db}
}

func (r *experimentRepository) Create(experiment *model.Experiment) error {
	return r.db.Create(experiment).Error
}

func (r *experimentRepository) GetByID(id uuid.UUID) (*model.Experiment, error) {
	var experiment model.Experiment
	err := r.db.Preload("Variants").Preload("Targeting").Preload("Metrics").
		Where("id = ?", id).First(&experiment).Error
	if err != nil {
		return nil, err
	}
	return &experiment, nil
}

func (r *experimentRepository) Update(experiment *model.Experiment) error {
	return r.db.Save(experiment).Error
}

func (r *experimentRepository) UpdateFields(id uuid.UUID, fields map[string]interface{}) error {
	return r.db.Model(&model.Experiment{}).Where("id = ?", id).Updates(fields).Error
}

func (r *experimentRepository) ReplaceVariants(experimentID uuid.UUID, variants []model.Variant) error {
	if err := r.db.Unscoped().Where("experiment_id = ?", experimentID).Delete(&model.Variant{}).Error; err != nil {
		return err
	}
	for i := range variants {
		variants[i].ExperimentID = experimentID
	}
	if len(variants) == 0 {
		return nil
	}
	return r.db.Create(&variants).Error
}

func (r *experimentRepository) ReplaceTargeting(experimentID uuid.UUID, targeting []model.ExperimentTargeting) error {
	if err := r.db.Unscoped().Where("experiment_id = ?", experimentID).Delete(&model.ExperimentTargeting{}).Error; err != nil {
		return err
	}
	for i := range targeting {
		targeting[i].ExperimentID = experimentID
	}
	if len(targeting) == 0 {
		return nil
	}
	return r.db.Create(&targeting).Error
}

func (r *experimentRepository) ReplaceMetrics(experimentID uuid.UUID, metrics []model.ExperimentMetric) error {
	if err := r.db.Unscoped().Where("experiment_id = ?", experimentID).Delete(&model.ExperimentMetric{}).Error; err != nil {
		return err
	}
	for i := range metrics {
		metrics[i].ExperimentID = experimentID
	}
	if len(metrics) == 0 {
		return nil
	}
	return r.db.Create(&metrics).Error
}

func (r *experimentRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.Experiment{}, id).Error
}

func (r *experimentRepository) ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.Experiment, int64, error) {
	var experiments []model.Experiment
	var total int64

	query := r.db.Model(&model.Experiment{}).Where("project_id = ?", projectID)
	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Preload("Variants").Preload("Targeting").Preload("Metrics").
		Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&experiments).Error
	if err != nil {
		return nil, 0, err
	}

	return experiments, total, nil
}

func (r *experimentRepository) ListByConfigGroup(configGroupID uuid.UUID, environment string) ([]model.Experiment, error) {
	var experiments []model.Experiment
	query := r.db.Preload("Variants").Preload("Targeting").Preload("Metrics").
		Where("config_group_id = ?", configGroupID)

	if environment != "" {
		query = query.Where("environment = ?", environment)
	}

	err := query.Order("created_at DESC").Find(&experiments).Error
	if err != nil {
		return nil, err
	}
	return experiments, nil
}

func (r *experimentRepository) CountRunning() (int64, error) {
	var count int64
	err := r.db.Model(&model.Experiment{}).Where("status = ?", "running").Count(&count).Error
	return count, err
}
