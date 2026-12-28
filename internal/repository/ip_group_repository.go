package repository

import (
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"gorm.io/gorm"
)

// IPGroupRepository IP 地址组仓储接口
type IPGroupRepository interface {
	Create(group *model.IPGroup) error
	GetByID(id uuid.UUID) (*model.IPGroup, error)
	GetByCode(projectID uuid.UUID, code string) (*model.IPGroup, error)
	Update(group *model.IPGroup) error
	Delete(id uuid.UUID) error
	ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.IPGroup, int64, error)
	ListAddresses(groupIDs []uuid.UUID) ([]model.IPAddress, error)
}

type ipGroupRepository struct {
	db *gorm.DB
}

func NewIPGroupRepository(db *gorm.DB) IPGroupRepository {
	return &ipGroupRepository{db: db}
}

func (r *ipGroupRepository) Create(group *model.IPGroup) error {
	return r.db.Create(group).Error
}

func (r *ipGroupRepository) GetByID(id uuid.UUID) (*model.IPGroup, error) {
	var group model.IPGroup
	err := r.db.Preload("Addresses").Where("id = ?", id).First(&group).Error
	if err != nil {
		return nil, err
	}
	return &group, nil
}

func (r *ipGroupRepository) GetByCode(projectID uuid.UUID, code string) (*model.IPGroup, error) {
	var group model.IPGroup
	err := r.db.Preload("Addresses").Where("project_id = ? AND code = ?", projectID, code).First(&group).Error
	if err != nil {
		return nil, err
	}
	return &group, nil
}

func (r *ipGroupRepository) Update(group *model.IPGroup) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(group).Error; err != nil {
			return err
		}
		if err := tx.Where("group_id = ?", group.ID).Delete(&model.IPAddress{}).Error; err != nil {
			return err
		}
		if len(group.Addresses) == 0 {
			return nil
		}
		for i := range group.Addresses {
			group.Addresses[i].ID = uuid.Nil
			group.Addresses[i].GroupID = group.ID
		}
		return tx.Create(&group.Addresses).Error
	})
}

func (r *ipGroupRepository) Delete(id uuid.UUID) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("group_id = ?", id).Delete(&model.IPAddress{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.IPGroup{}, id).Error
	})
}

func (r *ipGroupRepository) ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.IPGroup, int64, error) {
	var groups []model.IPGroup
	var total int64
	tx := r.db.Model(&model.IPGroup{}).Where("project_id = ?", projectID)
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
	err := tx.Preload("Addresses").
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&groups).Error
	return groups, total, err
}

func (r *ipGroupRepository) ListAddresses(groupIDs []uuid.UUID) ([]model.IPAddress, error) {
	if len(groupIDs) == 0 {
		return nil, nil
	}
	var addresses []model.IPAddress
	err := r.db.Where("group_id IN ?", groupIDs).Find(&addresses).Error
	return addresses, err
}
