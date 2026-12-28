package repository

import (
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"gorm.io/gorm"
)

// NotificationChannelRepository 通知渠道仓储接口
type NotificationChannelRepository interface {
	Create(channel *model.NotificationChannel) error
	GetByID(id uuid.UUID) (*model.NotificationChannel, error)
	ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.NotificationChannel, int64, error)
	Update(channel *model.NotificationChannel) error
	Delete(id uuid.UUID) error
}

type notificationChannelRepository struct {
	db *gorm.DB
}

func NewNotificationChannelRepository(db *gorm.DB) NotificationChannelRepository {
	return &notificationChannelRepository{db: db}
}

func (r *notificationChannelRepository) Create(channel *model.NotificationChannel) error {
	return r.db.Create(channel).Error
}

func (r *notificationChannelRepository) GetByID(id uuid.UUID) (*model.NotificationChannel, error) {
	var channel model.NotificationChannel
	err := r.db.Where("id = ?", id).First(&channel).Error
	if err != nil {
		return nil, err
	}
	return &channel, nil
}

func (r *notificationChannelRepository) ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.NotificationChannel, int64, error) {
	var channels []model.NotificationChannel
	var total int64
	tx := r.db.Model(&model.NotificationChannel{}).Where("project_id = ?", projectID)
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
	err := tx.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&channels).Error
	return channels, total, err
}

func (r *notificationChannelRepository) Update(channel *model.NotificationChannel) error {
	return r.db.Save(channel).Error
}

func (r *notificationChannelRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.NotificationChannel{}, id).Error
}
