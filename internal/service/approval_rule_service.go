package service

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/cache"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/realtime"
	"github.com/yanhuang/yanhuang/internal/repository"
	"gorm.io/gorm"
)

// ApprovalRuleService 审批规则配置服务接口
type ApprovalRuleService interface {
	Create(rule *model.ApprovalRule) (*model.ApprovalRule, error)
	GetByID(id uuid.UUID) (*model.ApprovalRule, error)
	Update(rule *model.ApprovalRule) (*model.ApprovalRule, error)
	Delete(id uuid.UUID) error
	List(projectID uuid.UUID, page, pageSize int) ([]model.ApprovalRule, int64, error)
	Find(projectID uuid.UUID, ruleType, environment, priority string) (*model.ApprovalRule, error)
}

type approvalRuleService struct {
	repo         *repository.Repository
	cache        *cache.Cache
	hub          *realtime.Hub
	notification NotificationService
}

func NewApprovalRuleService(
	repo *repository.Repository,
	c *cache.Cache,
	hub *realtime.Hub,
	notification NotificationService,
) ApprovalRuleService {
	return &approvalRuleService{repo: repo, cache: c, hub: hub, notification: notification}
}

func (s *approvalRuleService) Create(rule *model.ApprovalRule) (*model.ApprovalRule, error) {
	if _, err := s.repo.Project.GetByID(rule.ProjectID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if err := validateApprovalRule(rule); err != nil {
		return nil, err
	}
	if err := s.repo.ApprovalRule.Create(rule); err != nil {
		return nil, err
	}
	return s.repo.ApprovalRule.GetByID(rule.ID)
}

func (s *approvalRuleService) GetByID(id uuid.UUID) (*model.ApprovalRule, error) {
	return s.repo.ApprovalRule.GetByID(id)
}

func (s *approvalRuleService) Update(rule *model.ApprovalRule) (*model.ApprovalRule, error) {
	existing, err := s.repo.ApprovalRule.GetByID(rule.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if existing.ProjectID != rule.ProjectID {
		return nil, fmt.Errorf("%w: project_id cannot be changed", ErrInvalidParam)
	}
	if err := validateApprovalRule(rule); err != nil {
		return nil, err
	}
	if err := s.repo.ApprovalRule.Update(rule); err != nil {
		return nil, err
	}
	return s.repo.ApprovalRule.GetByID(rule.ID)
}

func (s *approvalRuleService) Delete(id uuid.UUID) error {
	if _, err := s.repo.ApprovalRule.GetByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	return s.repo.ApprovalRule.Delete(id)
}

func (s *approvalRuleService) List(projectID uuid.UUID, page, pageSize int) ([]model.ApprovalRule, int64, error) {
	return s.repo.ApprovalRule.List(projectID, page, pageSize)
}

func (s *approvalRuleService) Find(projectID uuid.UUID, ruleType, environment, priority string) (*model.ApprovalRule, error) {
	return s.repo.ApprovalRule.Find(projectID, ruleType, environment, priority)
}

func validateApprovalRule(rule *model.ApprovalRule) error {
	switch rule.Mode {
	case "serial", "parallel", "any":
	default:
		return fmt.Errorf("%w: approval mode must be serial, parallel or any", ErrInvalidParam)
	}
	switch rule.TimeoutAction {
	case "hold", "auto_approve", "auto_reject":
	default:
		return fmt.Errorf("%w: timeout_action must be hold, auto_approve or auto_reject", ErrInvalidParam)
	}
	if rule.TimeoutSeconds < 0 {
		return fmt.Errorf("%w: timeout_seconds cannot be negative", ErrInvalidParam)
	}
	if len(rule.Steps) == 0 {
		return fmt.Errorf("%w: at least one approval step is required", ErrInvalidParam)
	}
	for _, step := range rule.Steps {
		if step.ApproverID == nil && step.RoleCode == "" {
			return fmt.Errorf("%w: approval step requires approver_id or role_code", ErrInvalidParam)
		}
	}
	return nil
}
