package repository

import (
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"gorm.io/gorm"
)

// ConfigVersionRepository 配置版本仓储接口
type ConfigVersionRepository interface {
	Create(version *model.ConfigVersion) error
	GetByID(id uuid.UUID) (*model.ConfigVersion, error)
	GetLatestByConfigItem(configItemID uuid.UUID) (*model.ConfigVersion, error)
	ListByConfigItem(configItemID uuid.UUID, page, pageSize int) ([]model.ConfigVersion, int64, error)
	GetVersionNumber(configItemID uuid.UUID) (int, error)
}

type configVersionRepository struct {
	db *gorm.DB
}

func NewConfigVersionRepository(db *gorm.DB) ConfigVersionRepository {
	return &configVersionRepository{db: db}
}

func (r *configVersionRepository) Create(version *model.ConfigVersion) error {
	return r.db.Create(version).Error
}

func (r *configVersionRepository) GetByID(id uuid.UUID) (*model.ConfigVersion, error) {
	var version model.ConfigVersion
	err := r.db.Where("id = ?", id).First(&version).Error
	if err != nil {
		return nil, err
	}
	return &version, nil
}

func (r *configVersionRepository) GetLatestByConfigItem(configItemID uuid.UUID) (*model.ConfigVersion, error) {
	var version model.ConfigVersion
	err := r.db.Where("config_item_id = ?", configItemID).
		Order("version_number DESC").
		First(&version).Error
	if err != nil {
		return nil, err
	}
	return &version, nil
}

func (r *configVersionRepository) ListByConfigItem(configItemID uuid.UUID, page, pageSize int) ([]model.ConfigVersion, int64, error) {
	var versions []model.ConfigVersion
	var total int64

	query := r.db.Model(&model.ConfigVersion{}).Where("config_item_id = ?", configItemID)
	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Order("version_number DESC").Find(&versions).Error
	if err != nil {
		return nil, 0, err
	}

	return versions, total, nil
}

func (r *configVersionRepository) GetVersionNumber(configItemID uuid.UUID) (int, error) {
	var maxVersion int
	err := r.db.Model(&model.ConfigVersion{}).
		Where("config_item_id = ?", configItemID).
		Select("COALESCE(MAX(version_number), 0)").
		Scan(&maxVersion).Error
	if err != nil {
		return 0, err
	}
	return maxVersion, nil
}
