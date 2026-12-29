package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/repository"
	"gorm.io/gorm"
)

type ApprovalTemplateService interface {
	List(category, search string, page, pageSize int) ([]model.ApprovalTemplate, int64, error)
	GetByID(id uuid.UUID) (*model.ApprovalTemplate, error)
	Create(template *model.ApprovalTemplate) (*model.ApprovalTemplate, error)
	Update(id uuid.UUID, updates *model.ApprovalTemplate) (*model.ApprovalTemplate, error)
	Delete(id uuid.UUID) error
	Install(projectID, templateID, userID uuid.UUID) (*model.ApprovalRule, error)
}

type approvalTemplateService struct {
	repo *repository.Repository
}

func NewApprovalTemplateService(repo *repository.Repository) ApprovalTemplateService {
	return &approvalTemplateService{repo: repo}
}

func (s *approvalTemplateService) List(category, search string, page, pageSize int) ([]model.ApprovalTemplate, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	query := s.repo.DB().Model(&model.ApprovalTemplate{})
	if category != "" {
		query = query.Where("category = ?", category)
	}
	if search != "" {
		pattern := "%" + strings.ToLower(search) + "%"
		query = query.Where("lower(name) LIKE ? OR lower(code) LIKE ? OR lower(description) LIKE ?", pattern, pattern, pattern)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.ApprovalTemplate
	err := query.Order("official DESC, install_count DESC, created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error
	return items, total, err
}

func (s *approvalTemplateService) GetByID(id uuid.UUID) (*model.ApprovalTemplate, error) {
	var template model.ApprovalTemplate
	if err := s.repo.DB().First(&template, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &template, nil
}

func (s *approvalTemplateService) Create(template *model.ApprovalTemplate) (*model.ApprovalTemplate, error) {
	if err := validateApprovalTemplate(template); err != nil {
		return nil, err
	}
	if err := s.repo.DB().Create(template).Error; err != nil {
		return nil, err
	}
	return template, nil
}

func (s *approvalTemplateService) Update(id uuid.UUID, updates *model.ApprovalTemplate) (*model.ApprovalTemplate, error) {
	template, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}
	if updates.Name != "" {
		template.Name = updates.Name
	}
	if updates.Code != "" {
		template.Code = updates.Code
	}
	template.Description = updates.Description
	if updates.Category != "" {
		template.Category = updates.Category
	}
	if updates.ApprovalType != "" {
		template.ApprovalType = updates.ApprovalType
	}
	if updates.Environment != "" {
		template.Environment = updates.Environment
	}
	if updates.Priority != "" {
		template.Priority = updates.Priority
	}
	if updates.Mode != "" {
		template.Mode = updates.Mode
	}
	template.TimeoutSeconds = updates.TimeoutSeconds
	if updates.TimeoutAction != "" {
		template.TimeoutAction = updates.TimeoutAction
	}
	if len(updates.Definition) > 0 {
		template.Definition = updates.Definition
	}
	template.Official = updates.Official
	if err := validateApprovalTemplate(template); err != nil {
		return nil, err
	}
	if err := s.repo.DB().Save(template).Error; err != nil {
		return nil, err
	}
	return template, nil
}

func (s *approvalTemplateService) Delete(id uuid.UUID) error {
	template, err := s.GetByID(id)
	if err != nil {
		return err
	}
	return s.repo.DB().Delete(template).Error
}

func (s *approvalTemplateService) Install(projectID, templateID, userID uuid.UUID) (*model.ApprovalRule, error) {
	template, err := s.GetByID(templateID)
	if err != nil {
		return nil, err
	}
	if _, err := s.repo.Project.GetByID(projectID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	var definition struct {
		Steps []struct {
			Order      int        `json:"order"`
			ApproverID *uuid.UUID `json:"approver_id"`
			RoleCode   string     `json:"role_code"`
			Required   bool       `json:"required"`
		} `json:"steps"`
	}
	if err := json.Unmarshal(template.Definition, &definition); err != nil {
		return nil, fmt.Errorf("%w: approval template definition is invalid", ErrInvalidParam)
	}
	rule := &model.ApprovalRule{
		ProjectID:      projectID,
		Name:           template.Name,
		Type:           template.ApprovalType,
		Environment:    template.Environment,
		Priority:       template.Priority,
		Mode:           template.Mode,
		TimeoutSeconds: template.TimeoutSeconds,
		TimeoutAction:  template.TimeoutAction,
		Enabled:        true,
	}
	for _, step := range definition.Steps {
		rule.Steps = append(rule.Steps, model.ApprovalRuleStep{
			Order: step.Order, ApproverID: step.ApproverID, RoleCode: step.RoleCode, Required: step.Required,
		})
	}
	if err := validateApprovalRule(rule); err != nil {
		return nil, err
	}
	if err := s.repo.ApprovalRule.Create(rule); err != nil {
		return nil, err
	}
	if err := s.repo.DB().Model(template).UpdateColumn("install_count", gorm.Expr("install_count + 1")).Error; err != nil {
		return nil, err
	}
	return s.repo.ApprovalRule.GetByID(rule.ID)
}

func validateApprovalTemplate(template *model.ApprovalTemplate) error {
	if strings.TrimSpace(template.Name) == "" || strings.TrimSpace(template.Code) == "" {
		return fmt.Errorf("%w: template name and code are required", ErrInvalidParam)
	}
	switch template.Mode {
	case "serial", "parallel", "any":
	default:
		return fmt.Errorf("%w: approval mode must be serial, parallel or any", ErrInvalidParam)
	}
	switch template.TimeoutAction {
	case "hold", "auto_approve", "auto_reject":
	default:
		return fmt.Errorf("%w: timeout_action must be hold, auto_approve or auto_reject", ErrInvalidParam)
	}
	if template.TimeoutSeconds < 0 {
		return fmt.Errorf("%w: timeout_seconds cannot be negative", ErrInvalidParam)
	}
	var definition struct {
		Steps []struct {
			ApproverID *uuid.UUID `json:"approver_id"`
			RoleCode   string     `json:"role_code"`
		} `json:"steps"`
	}
	if err := json.Unmarshal(template.Definition, &definition); err != nil {
		return fmt.Errorf("%w: definition must be JSON", ErrInvalidParam)
	}
	if len(definition.Steps) == 0 {
		return fmt.Errorf("%w: at least one approval step is required", ErrInvalidParam)
	}
	for _, step := range definition.Steps {
		if step.ApproverID == nil && step.RoleCode == "" {
			return fmt.Errorf("%w: approval step requires approver_id or role_code", ErrInvalidParam)
		}
	}
	return nil
}
