package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/cache"
	"github.com/yanhuang/yanhuang/internal/config"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/realtime"
	"github.com/yanhuang/yanhuang/internal/repository"
	"gorm.io/gorm"
)

// ApprovalService 审批服务接口
type ApprovalService interface {
	CreateTicket(ticket *model.ApprovalTicket) (*model.ApprovalTicket, error)
	GetTicketByID(id uuid.UUID) (*model.ApprovalTicket, error)
	ListTicketsByProject(projectID uuid.UUID, status string, page, pageSize int) ([]model.ApprovalTicket, int64, error)
	ListTicketsBySubmitter(submitterID uuid.UUID, page, pageSize int) ([]model.ApprovalTicket, int64, error)
	ListTicketsByApprover(approverID uuid.UUID, page, pageSize int) ([]model.ApprovalTicket, int64, error)
	Approve(ticketID uuid.UUID, approverID uuid.UUID, comment string) error
	Reject(ticketID uuid.UUID, approverID uuid.UUID, comment string) error
	Comment(ticketID uuid.UUID, userID uuid.UUID, comment string) error
	Cancel(ticketID uuid.UUID, submitterID uuid.UUID) error
	ProcessTimeouts(ctx context.Context) error
	FieldDiff(ticketID uuid.UUID) ([]ApprovalFieldDiff, error)
	StartTimeoutChecker(ctx context.Context) error
}

type approvalService struct {
	repo         *repository.Repository
	cfg          *config.Config
	cache        *cache.Cache
	hub          *realtime.Hub
	notification NotificationService
}

func NewApprovalService(repo *repository.Repository, cfg *config.Config, c *cache.Cache, hub *realtime.Hub, notification NotificationService) ApprovalService {
	return &approvalService{repo: repo, cfg: cfg, cache: c, hub: hub, notification: notification}
}

func (s *approvalService) notifyConfigItemMutation(targetID uuid.UUID) {
	item, err := s.repo.ConfigItem.GetByID(targetID)
	if err != nil {
		return
	}
	version, _ := s.repo.ConfigVersion.GetVersionNumber(item.ID)
	notifyConfigMutation(s.repo, s.cache, s.hub, item.ProjectID, item.GroupID, item.Key, version)
}

func isConfigTicket(ticketType string) bool {
	return ticketType == "config_publish" || ticketType == "config_rollback"
}

func (s *approvalService) CreateTicket(ticket *model.ApprovalTicket) (*model.ApprovalTicket, error) {
	if ticket.Type == "" || ticket.TargetID == uuid.Nil {
		return nil, fmt.Errorf("%w: type and target_id are required", ErrInvalidParam)
	}
	if _, err := s.repo.Project.GetByID(ticket.ProjectID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	ticket.Status = "pending"
	if ticket.Priority == "" {
		ticket.Priority = "normal"
	}
	if ticket.Environment == "" {
		ticket.Environment = "default"
	}

	if ticket.ChangeDiff == nil {
		ticket.ChangeDiff = model.JSON{}
	}
	rule, err := s.repo.ApprovalRule.Find(ticket.ProjectID, ticket.Type, ticket.Environment, ticket.Priority)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if rule != nil {
		ticket.ChangeDiff["approval_rule_id"] = rule.ID.String()
		ticket.ChangeDiff["approval_mode"] = rule.Mode
		ticket.ChangeDiff["approval_timeout_action"] = rule.TimeoutAction
		if rule.TimeoutSeconds > 0 {
			ticket.ChangeDiff["approval_deadline"] = time.Now().Add(time.Duration(rule.TimeoutSeconds) * time.Second).UTC().Format(time.RFC3339Nano)
		}
		steps := make([]map[string]interface{}, 0, len(rule.Steps))
		for _, step := range rule.Steps {
			entry := map[string]interface{}{"order": step.Order, "required": step.Required, "role_code": step.RoleCode}
			if step.ApproverID != nil {
				entry["approver_id"] = step.ApproverID.String()
			}
			steps = append(steps, entry)
		}
		ticket.ChangeDiff["approval_steps"] = steps
		ticket.ChangeDiff["current_approval_step"] = 0
		channelIDs := make([]string, 0, len(rule.NotifyChannelIDs))
		for _, id := range rule.NotifyChannelIDs {
			channelIDs = append(channelIDs, id.String())
		}
		ticket.ChangeDiff["notification_channels"] = channelIDs
	}
	if ticket.Priority == "high" || ticket.Priority == "critical" {
		ticket.ChangeDiff["approval_priority"] = ticket.Priority
	}

	if err := s.repo.Approval.CreateTicket(ticket); err != nil {
		return nil, err
	}
	s.notifyTicket(ticket, "approval.created", "待审批配置变更")
	return ticket, nil
}

func (s *approvalService) GetTicketByID(id uuid.UUID) (*model.ApprovalTicket, error) {
	return s.repo.Approval.GetTicketByID(id)
}

func (s *approvalService) ListTicketsByProject(projectID uuid.UUID, status string, page, pageSize int) ([]model.ApprovalTicket, int64, error) {
	return s.repo.Approval.ListTicketsByProject(projectID, status, page, pageSize)
}

func (s *approvalService) ListTicketsBySubmitter(submitterID uuid.UUID, page, pageSize int) ([]model.ApprovalTicket, int64, error) {
	return s.repo.Approval.ListTicketsBySubmitter(submitterID, page, pageSize)
}

func (s *approvalService) ListTicketsByApprover(approverID uuid.UUID, page, pageSize int) ([]model.ApprovalTicket, int64, error) {
	return s.repo.Approval.ListTicketsByApprover(approverID, page, pageSize)
}

func (s *approvalService) notifyTicket(ticket *model.ApprovalTicket, event string, subject string) {
	if s.notification == nil || ticket.ChangeDiff == nil {
		return
	}
	raw, ok := ticket.ChangeDiff["notification_channels"]
	if !ok {
		return
	}
	values := toStringSlice(raw)
	ids := make([]uuid.UUID, 0, len(values))
	for _, value := range values {
		if id, err := uuid.Parse(value); err == nil {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return
	}
	subject = fmt.Sprintf("%s: %s", subject, ticket.Type)
	body := fmt.Sprintf("项目 %s 的 %s 审批单状态已更新。\n环境: %s\n提交人: %s", ticket.ProjectID, ticket.Type, ticket.Environment, ticket.SubmitterID)
	results := s.notification.Send(ticket.ProjectID, ids, event, subject, body)
	for _, result := range results {
		status := "sent"
		message := result.Error
		if result.Status == "failed" {
			status = "failed"
		}
		_ = s.repo.Approval.CreateNotificationLog(&model.ApprovalNotificationLog{
			TicketID:  ticket.ID,
			ChannelID: result.ChannelID,
			Event:     event,
			Status:    status,
			Error:     message,
			SentAt:    time.Now(),
		})
	}
}

func (s *approvalService) applyApprovalRules(ticket *model.ApprovalTicket, approverID uuid.UUID, currentApprover bool) (bool, error) {
	if ticket.ChangeDiff == nil {
		return true, nil
	}
	mode, _ := ticket.ChangeDiff["approval_mode"].(string)
	if mode == "" {
		return true, nil
	}
	steps := toStepMaps(ticket.ChangeDiff["approval_steps"])
	if len(steps) == 0 {
		return true, nil
	}
	records, err := s.repo.Approval.ListRecordsByTicket(ticket.ID)
	if err != nil {
		return false, err
	}
	approved := make(map[string]bool)
	approvedByRole := make(map[string]bool)
	for _, record := range records {
		if record.Action != "approve" {
			continue
		}
		approved[record.ApproverID.String()] = true
		if user, err := s.repo.User.GetByID(record.ApproverID); err == nil {
			for _, role := range user.Roles {
				approvedByRole[role.Code] = true
			}
		}
	}
	if currentApprover {
		approved[approverID.String()] = true
		if user, err := s.repo.User.GetByID(approverID); err == nil {
			for _, role := range user.Roles {
				approvedByRole[role.Code] = true
			}
		}
	}

	if mode == "any" {
		for _, step := range steps {
			if matchesApprovalStep(step, approverID, approved, approvedByRole) {
				return true, nil
			}
		}
		return false, nil
	}

	for _, step := range steps {
		if step["required"] == false {
			continue
		}
		if !matchesApprovalStep(step, approverID, approved, approvedByRole) {
			return false, nil
		}
	}
	return true, nil
}

func toStepMaps(raw interface{}) []map[string]interface{} {
	switch typed := raw.(type) {
	case []map[string]interface{}:
		return typed
	case []interface{}:
		out := make([]map[string]interface{}, 0, len(typed))
		for _, item := range typed {
			if m, ok := item.(map[string]interface{}); ok {
				out = append(out, m)
			}
		}
		return out
	default:
		return nil
	}
}

func matchesApprovalStep(step map[string]interface{}, approverID uuid.UUID, approved map[string]bool, approvedByRole map[string]bool) bool {
	if approverID.String() == fmt.Sprint(step["approver_id"]) && approved[approverID.String()] {
		return true
	}
	role, _ := step["role_code"].(string)
	if role != "" && approvedByRole[role] {
		return true
	}
	return false
}

func (s *approvalService) Approve(ticketID uuid.UUID, approverID uuid.UUID, comment string) error {
	var applied bool
	var targetID uuid.UUID
	var ticketType string
	err := s.repo.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.New(tx)
		ticket, err := txRepo.Approval.GetTicketByIDForUpdate(ticketID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}

		if ticket.Status != "pending" {
			return ErrInvalidStatus
		}
		if ticket.SubmitterID == approverID {
			return fmt.Errorf("%w: cannot approve own ticket", ErrForbidden)
		}

		completed, err := s.applyApprovalRules(ticket, approverID, true)
		if err != nil {
			return err
		}
		if completed {
			appliedResult, err := applyApprovalToConfigItem(txRepo, ticket)
			if err != nil {
				return err
			}
			applied = appliedResult
		}
		targetID = ticket.TargetID
		ticketType = ticket.Type

		record := &model.ApprovalRecord{
			TicketID:   ticketID,
			ApproverID: approverID,
			Action:     "approve",
			Comment:    comment,
			ActionAt:   time.Now(),
		}
		if err := txRepo.Approval.CreateRecord(record); err != nil {
			return err
		}

		if applied || completed {
			ticket.Status = "completed"
		} else {
			ticket.Status = "approved"
		}
		now := time.Now()
		ticket.ResolvedAt = &now
		return txRepo.Approval.UpdateTicket(ticket)
	})
	if err != nil {
		return err
	}
	if applied && isConfigTicket(ticketType) {
		s.notifyConfigItemMutation(targetID)
	}
	if ticket, err := s.repo.Approval.GetTicketByID(ticketID); err == nil {
		s.notifyTicket(ticket, "approval.approved", "审批通过")
	}
	return nil
}

func (s *approvalService) Reject(ticketID uuid.UUID, approverID uuid.UUID, comment string) error {
	var targetID uuid.UUID
	var ticketType string
	err := s.repo.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.New(tx)
		ticket, err := txRepo.Approval.GetTicketByIDForUpdate(ticketID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}

		if ticket.Status != "pending" {
			return ErrInvalidStatus
		}
		if ticket.SubmitterID == approverID {
			return fmt.Errorf("%w: cannot reject own ticket", ErrForbidden)
		}

		if err := revertConfigItemStatus(txRepo, ticket); err != nil {
			return err
		}
		targetID = ticket.TargetID
		ticketType = ticket.Type

		record := &model.ApprovalRecord{
			TicketID:   ticketID,
			ApproverID: approverID,
			Action:     "reject",
			Comment:    comment,
			ActionAt:   time.Now(),
		}
		if err := txRepo.Approval.CreateRecord(record); err != nil {
			return err
		}

		ticket.Status = "rejected"
		now := time.Now()
		ticket.ResolvedAt = &now
		return txRepo.Approval.UpdateTicket(ticket)
	})
	if err != nil {
		return err
	}
	if isConfigTicket(ticketType) {
		s.notifyConfigItemMutation(targetID)
	}
	if ticket, err := s.repo.Approval.GetTicketByID(ticketID); err == nil {
		s.notifyTicket(ticket, "approval.rejected", "审批驳回")
	}
	return nil
}

func (s *approvalService) ProcessTimeouts(ctx context.Context) error {
	tickets, err := s.repo.Approval.ListExpiredPending(time.Now().Add(-24*time.Hour), 1, 500)
	if err != nil {
		return err
	}
	for _, ticket := range tickets {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if ticket.ChangeDiff == nil {
			continue
		}
		raw, ok := ticket.ChangeDiff["approval_deadline"].(string)
		if !ok || raw == "" {
			continue
		}
		deadline, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil || deadline.After(time.Now()) {
			continue
		}
		action, _ := ticket.ChangeDiff["approval_timeout_action"].(string)
		if action == "auto_approve" || action == "auto_reject" {
			if err := s.resolveTimeout(ticket.ID, action); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *approvalService) StartTimeoutChecker(ctx context.Context) error {
	interval := time.Duration(s.cfg.Notification.TimeoutCheckSeconds) * time.Second
	if interval <= 0 {
		interval = time.Minute
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := s.ProcessTimeouts(ctx); err != nil {
					slog.Warn("approval_timeout_processing_failed", "error", err)
				}
			}
		}
	}()
	return nil
}

func (s *approvalService) resolveTimeout(ticketID uuid.UUID, action string) error {
	var targetID uuid.UUID
	var ticketType string
	err := s.repo.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.New(tx)
		ticket, err := txRepo.Approval.GetTicketByIDForUpdate(ticketID)
		if err != nil {
			return err
		}
		if ticket.Status != "pending" {
			return nil
		}
		targetID = ticket.TargetID
		ticketType = ticket.Type
		if action == "auto_approve" {
			applied, err := applyApprovalToConfigItem(txRepo, ticket)
			if err != nil {
				return err
			}
			if applied {
				ticket.Status = "completed"
			} else {
				ticket.Status = "approved"
			}
		} else {
			if err := revertConfigItemStatus(txRepo, ticket); err != nil {
				return err
			}
			ticket.Status = "rejected"
		}
		record := &model.ApprovalRecord{
			TicketID:   ticketID,
			ApproverID: ticket.SubmitterID,
			Action:     "approve",
			Comment:    "timeout auto action: " + action,
			ActionAt:   time.Now(),
		}
		if err := txRepo.Approval.CreateRecord(record); err != nil {
			return err
		}
		now := time.Now()
		ticket.ResolvedAt = &now
		return txRepo.Approval.UpdateTicket(ticket)
	})
	if err != nil {
		return err
	}
	if isConfigTicket(ticketType) {
		s.notifyConfigItemMutation(targetID)
	}
	if ticket, err := s.repo.Approval.GetTicketByID(ticketID); err == nil {
		event := "approval.timeout_rejected"
		subject := "审批超时自动驳回"
		if action == "auto_approve" {
			event = "approval.timeout_approved"
			subject = "审批超时自动通过"
		}
		s.notifyTicket(ticket, event, subject)
	}
	return nil
}
func (s *approvalService) Comment(ticketID uuid.UUID, userID uuid.UUID, comment string) error {
	if _, err := s.repo.Approval.GetTicketByID(ticketID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}

	record := &model.ApprovalRecord{
		TicketID:   ticketID,
		ApproverID: userID,
		Action:     "comment",
		Comment:    comment,
		ActionAt:   time.Now(),
	}

	return s.repo.Approval.CreateRecord(record)
}

func (s *approvalService) Cancel(ticketID uuid.UUID, submitterID uuid.UUID) error {
	var targetID uuid.UUID
	var ticketType string
	err := s.repo.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.New(tx)
		ticket, err := txRepo.Approval.GetTicketByIDForUpdate(ticketID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}

		if ticket.SubmitterID != submitterID {
			return ErrUnauthorized
		}
		if ticket.Status != "pending" {
			return ErrInvalidStatus
		}

		if err := revertConfigItemStatus(txRepo, ticket); err != nil {
			return err
		}
		targetID = ticket.TargetID
		ticketType = ticket.Type

		ticket.Status = "cancelled"
		now := time.Now()
		ticket.ResolvedAt = &now
		return txRepo.Approval.UpdateTicket(ticket)
	})
	if err != nil {
		return err
	}
	if isConfigTicket(ticketType) {
		s.notifyConfigItemMutation(targetID)
	}
	return nil
}
