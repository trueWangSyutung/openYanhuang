package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/cache"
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
}

type approvalService struct {
	repo  *repository.Repository
	cache *cache.Cache
	hub   *realtime.Hub
}

func NewApprovalService(repo *repository.Repository, c *cache.Cache, hub *realtime.Hub) ApprovalService {
	return &approvalService{repo: repo, cache: c, hub: hub}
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

	if err := s.repo.Approval.CreateTicket(ticket); err != nil {
		return nil, err
	}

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

		appliedResult, err := applyApprovalToConfigItem(txRepo, ticket)
		if err != nil {
			return err
		}
		applied = appliedResult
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

		if applied {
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
