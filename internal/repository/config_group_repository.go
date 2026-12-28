package repository

import (
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"gorm.io/gorm"
)

// ConfigGroupRepository 配置组合仓储接口
type ConfigGroupRepository interface {
	Create(group *model.ConfigGroup) error
	GetByID(id uuid.UUID) (*model.ConfigGroup, error)
	GetByCode(projectID uuid.UUID, code string) (*model.ConfigGroup, error)
	Update(group *model.ConfigGroup) error
	Delete(id uuid.UUID) error
	ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.ConfigGroup, int64, error)
}

type configGroupRepository struct {
	db *gorm.DB
}

func NewConfigGroupRepository(db *gorm.DB) ConfigGroupRepository {
	return &configGroupRepository{db: db}
}

func (r *configGroupRepository) Create(group *model.ConfigGroup) error {
	return r.db.Create(group).Error
}

func (r *configGroupRepository) GetByID(id uuid.UUID) (*model.ConfigGroup, error) {
	var group model.ConfigGroup
	err := r.db.Preload("ConfigItems").Where("id = ?", id).First(&group).Error
	if err != nil {
		return nil, err
	}
	return &group, nil
}

func (r *configGroupRepository) GetByCode(projectID uuid.UUID, code string) (*model.ConfigGroup, error) {
	var group model.ConfigGroup
	err := r.db.Where("project_id = ? AND code = ?", projectID, code).First(&group).Error
	if err != nil {
		return nil, err
	}
	return &group, nil
}

func (r *configGroupRepository) Update(group *model.ConfigGroup) error {
	return r.db.Save(group).Error
}

func (r *configGroupRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.ConfigGroup{}, id).Error
}

func (r *configGroupRepository) ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.ConfigGroup, int64, error) {
	var groups []model.ConfigGroup
	var total int64

	query := r.db.Model(&model.ConfigGroup{}).Where("project_id = ?", projectID)
	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&groups).Error
	if err != nil {
		return nil, 0, err
	}

	return groups, total, nil
}
