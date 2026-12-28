package repository

import (
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"gorm.io/gorm"
)

// AppRepository 应用仓储接口
type AppRepository interface {
	Create(app *model.App) error
	GetByID(id uuid.UUID) (*model.App, error)
	GetByAppKey(appKey string) (*model.App, error)
	GetByPackageName(packageName string) (*model.App, error)
	Update(app *model.App) error
	Delete(id uuid.UUID) error
	ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.App, int64, error)
	ValidateApp(appKey, packageName string) (*model.App, error)
	ValidateAppInProject(projectID uuid.UUID, appKey, packageName string) (*model.App, error)
}

type appRepository struct {
	db *gorm.DB
}

func NewAppRepository(db *gorm.DB) AppRepository {
	return &appRepository{db: db}
}

func (r *appRepository) Create(app *model.App) error {
	return r.db.Create(app).Error
}

func (r *appRepository) GetByID(id uuid.UUID) (*model.App, error) {
	var app model.App
	err := r.db.Where("id = ?", id).First(&app).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (r *appRepository) GetByAppKey(appKey string) (*model.App, error) {
	var app model.App
	err := r.db.Where("app_key = ?", appKey).First(&app).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (r *appRepository) GetByPackageName(packageName string) (*model.App, error) {
	var app model.App
	err := r.db.Where("package_name = ?", packageName).First(&app).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (r *appRepository) Update(app *model.App) error {
	return r.db.Save(app).Error
}

func (r *appRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.App{}, id).Error
}

func (r *appRepository) ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.App, int64, error) {
	var apps []model.App
	var total int64

	query := r.db.Model(&model.App{}).Where("project_id = ?", projectID)
	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&apps).Error
	if err != nil {
		return nil, 0, err
	}

	return apps, total, nil
}

// ValidateApp 验证应用（包名+AppKey一致性）
func (r *appRepository) ValidateApp(appKey, packageName string) (*model.App, error) {
	var app model.App
	err := r.db.Where("app_key = ? AND package_name = ? AND status = ?", appKey, packageName, "active").First(&app).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}

// ValidateAppInProject 验证应用属于指定项目且处于启用状态
func (r *appRepository) ValidateAppInProject(projectID uuid.UUID, appKey, packageName string) (*model.App, error) {
	var app model.App
	err := r.db.Where("project_id = ? AND app_key = ? AND package_name = ? AND status = ?",
		projectID, appKey, packageName, "active").First(&app).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}
