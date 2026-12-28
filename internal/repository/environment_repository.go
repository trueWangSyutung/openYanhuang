package repository

import (
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"gorm.io/gorm"
)

// EnvironmentRepository 环境实体仓储接口
type EnvironmentRepository interface {
	Create(environment *model.Environment) error
	GetByID(id uuid.UUID) (*model.Environment, error)
	GetByCode(projectID uuid.UUID, code string) (*model.Environment, error)
	Update(environment *model.Environment) error
	Delete(id uuid.UUID) error
	ListByProject(projectID uuid.UUID) ([]model.Environment, error)
	List(projectID uuid.UUID, page, pageSize int) ([]model.Environment, int64, error)
}

type environmentRepository struct {
	db *gorm.DB
}

func NewEnvironmentRepository(db *gorm.DB) EnvironmentRepository {
	return &environmentRepository{db: db}
}

func (r *environmentRepository) Create(environment *model.Environment) error {
	return r.db.Create(environment).Error
}

func (r *environmentRepository) GetByID(id uuid.UUID) (*model.Environment, error) {
	var environment model.Environment
	err := r.db.Where("id = ?", id).First(&environment).Error
	if err != nil {
		return nil, err
	}
	return &environment, nil
}

func (r *environmentRepository) GetByCode(projectID uuid.UUID, code string) (*model.Environment, error) {
	var environment model.Environment
	err := r.db.Where("project_id = ? AND code = ?", projectID, code).First(&environment).Error
	if err != nil {
		return nil, err
	}
	return &environment, nil
}

func (r *environmentRepository) Update(environment *model.Environment) error {
	return r.db.Save(environment).Error
}

func (r *environmentRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.Environment{}, id).Error
}

func (r *environmentRepository) ListByProject(projectID uuid.UUID) ([]model.Environment, error) {
	var environments []model.Environment
	err := r.db.Where("project_id = ?", projectID).Order("sort ASC, created_at ASC").Find(&environments).Error
	return environments, err
}

func (r *environmentRepository) List(projectID uuid.UUID, page, pageSize int) ([]model.Environment, int64, error) {
	var environments []model.Environment
	var total int64
	tx := r.db.Model(&model.Environment{}).Where("project_id = ?", projectID)
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	err := tx.Order("sort ASC, created_at ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&environments).Error
	return environments, total, err
}
