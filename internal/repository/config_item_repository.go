package repository

import (
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ConfigItemRepository 配置项仓储接口
type ConfigItemRepository interface {
	Create(item *model.ConfigItem) error
	GetByID(id uuid.UUID) (*model.ConfigItem, error)
	GetByIDForUpdate(id uuid.UUID) (*model.ConfigItem, error)
	GetByKey(projectID uuid.UUID, key string) (*model.ConfigItem, error)
	Update(item *model.ConfigItem) error
	UpdateFields(id uuid.UUID, fields map[string]interface{}) error
	Delete(id uuid.UUID) error
	ListByGroup(groupID uuid.UUID, page, pageSize int) ([]model.ConfigItem, int64, error)
	ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.ConfigItem, int64, error)
	Search(projectID uuid.UUID, keyword string, page, pageSize int) ([]model.ConfigItem, int64, error)
}

type configItemRepository struct {
	db *gorm.DB
}

func NewConfigItemRepository(db *gorm.DB) ConfigItemRepository {
	return &configItemRepository{db: db}
}

func (r *configItemRepository) Create(item *model.ConfigItem) error {
	return r.db.Create(item).Error
}

func (r *configItemRepository) GetByID(id uuid.UUID) (*model.ConfigItem, error) {
	var item model.ConfigItem
	err := r.db.Preload("Versions", func(db *gorm.DB) *gorm.DB {
		return db.Order("version_number DESC")
	}).Where("id = ?", id).First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *configItemRepository) GetByIDForUpdate(id uuid.UUID) (*model.ConfigItem, error) {
	var item model.ConfigItem
	err := r.db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *configItemRepository) GetByKey(projectID uuid.UUID, key string) (*model.ConfigItem, error) {
	var item model.ConfigItem
	err := r.db.Where("project_id = ? AND key = ?", projectID, key).First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *configItemRepository) Update(item *model.ConfigItem) error {
	return r.db.Save(item).Error
}

func (r *configItemRepository) UpdateFields(id uuid.UUID, fields map[string]interface{}) error {
	return r.db.Model(&model.ConfigItem{}).Where("id = ?", id).Updates(fields).Error
}

func (r *configItemRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.ConfigItem{}, id).Error
}

func (r *configItemRepository) ListByGroup(groupID uuid.UUID, page, pageSize int) ([]model.ConfigItem, int64, error) {
	var items []model.ConfigItem
	var total int64

	query := r.db.Model(&model.ConfigItem{}).Where("group_id = ?", groupID)
	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&items).Error
	if err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (r *configItemRepository) ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.ConfigItem, int64, error) {
	var items []model.ConfigItem
	var total int64

	query := r.db.Model(&model.ConfigItem{}).Where("project_id = ?", projectID)
	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&items).Error
	if err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (r *configItemRepository) Search(projectID uuid.UUID, keyword string, page, pageSize int) ([]model.ConfigItem, int64, error) {
	var items []model.ConfigItem
	var total int64

	query := r.db.Model(&model.ConfigItem{}).Where("project_id = ?", projectID)
	if keyword != "" {
		query = query.Where("key ILIKE ? OR description ILIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&items).Error
	if err != nil {
		return nil, 0, err
	}

	return items, total, nil
}
