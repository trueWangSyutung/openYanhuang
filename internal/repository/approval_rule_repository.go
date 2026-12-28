package repository

import (
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"gorm.io/gorm"
)

// ApprovalRuleRepository 审批规则仓储接口
type ApprovalRuleRepository interface {
	Create(rule *model.ApprovalRule) error
	GetByID(id uuid.UUID) (*model.ApprovalRule, error)
	Update(rule *model.ApprovalRule) error
	Delete(id uuid.UUID) error
	List(projectID uuid.UUID, page, pageSize int) ([]model.ApprovalRule, int64, error)
	Find(projectID uuid.UUID, ruleType, environment, priority string) (*model.ApprovalRule, error)
}

type approvalRuleRepository struct {
	db *gorm.DB
}

func NewApprovalRuleRepository(db *gorm.DB) ApprovalRuleRepository {
	return &approvalRuleRepository{db: db}
}

func (r *approvalRuleRepository) Create(rule *model.ApprovalRule) error {
	return r.db.Create(rule).Error
}

func (r *approvalRuleRepository) GetByID(id uuid.UUID) (*model.ApprovalRule, error) {
	var rule model.ApprovalRule
	err := r.db.Preload("Steps", func(tx *gorm.DB) *gorm.DB {
		return tx.Order("\"order\" ASC")
	}).Where("id = ?", id).First(&rule).Error
	if err != nil {
		return nil, err
	}
	return &rule, nil
}

func (r *approvalRuleRepository) Update(rule *model.ApprovalRule) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(rule).Error; err != nil {
			return err
		}
		if err := tx.Where("rule_id = ?", rule.ID).Delete(&model.ApprovalRuleStep{}).Error; err != nil {
			return err
		}
		if len(rule.Steps) == 0 {
			return nil
		}
		for i := range rule.Steps {
			rule.Steps[i].ID = uuid.Nil
			rule.Steps[i].RuleID = rule.ID
		}
		return tx.Create(&rule.Steps).Error
	})
}

func (r *approvalRuleRepository) Delete(id uuid.UUID) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("rule_id = ?", id).Delete(&model.ApprovalRuleStep{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.ApprovalRule{}, id).Error
	})
}

func (r *approvalRuleRepository) List(projectID uuid.UUID, page, pageSize int) ([]model.ApprovalRule, int64, error) {
	var rules []model.ApprovalRule
	var total int64
	tx := r.db.Model(&model.ApprovalRule{}).Where("project_id = ?", projectID)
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
	err := tx.Preload("Steps").Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rules).Error
	return rules, total, err
}

func (r *approvalRuleRepository) Find(projectID uuid.UUID, ruleType, environment, priority string) (*model.ApprovalRule, error) {
	var rule model.ApprovalRule
	err := r.db.Preload("Steps", func(tx *gorm.DB) *gorm.DB {
		return tx.Order("\"order\" ASC")
	}).Where(
		"project_id = ? AND enabled = ? AND type = ? AND environment IN (?, '*')",
		projectID, true, ruleType, environment,
	).Order("environment <> '*'").Order("created_at DESC").First(&rule).Error
	if err != nil {
		return nil, err
	}
	return &rule, nil
}
