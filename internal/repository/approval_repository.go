package repository

import (
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ApprovalRepository 审批仓储接口
type ApprovalRepository interface {
	CreateTicket(ticket *model.ApprovalTicket) error
	GetTicketByID(id uuid.UUID) (*model.ApprovalTicket, error)
	GetTicketByIDForUpdate(id uuid.UUID) (*model.ApprovalTicket, error)
	UpdateTicket(ticket *model.ApprovalTicket) error
	ListTicketsByProject(projectID uuid.UUID, status string, page, pageSize int) ([]model.ApprovalTicket, int64, error)
	ListTicketsBySubmitter(submitterID uuid.UUID, page, pageSize int) ([]model.ApprovalTicket, int64, error)
	ListTicketsByApprover(approverID uuid.UUID, page, pageSize int) ([]model.ApprovalTicket, int64, error)
	ListExpiredPending(before time.Time, page, pageSize int) ([]model.ApprovalTicket, error)
	CreateRecord(record *model.ApprovalRecord) error
	ListRecordsByTicket(ticketID uuid.UUID) ([]model.ApprovalRecord, error)
	CreateNotificationLog(log *model.ApprovalNotificationLog) error
	ListNotificationLogs(ticketID uuid.UUID) ([]model.ApprovalNotificationLog, error)
}

type approvalRepository struct {
	db *gorm.DB
}

func NewApprovalRepository(db *gorm.DB) ApprovalRepository {
	return &approvalRepository{db: db}
}

func (r *approvalRepository) CreateTicket(ticket *model.ApprovalTicket) error {
	return r.db.Create(ticket).Error
}

func (r *approvalRepository) GetTicketByID(id uuid.UUID) (*model.ApprovalTicket, error) {
	var ticket model.ApprovalTicket
	err := r.db.Preload("Records").Where("id = ?", id).First(&ticket).Error
	if err != nil {
		return nil, err
	}
	return &ticket, nil
}

func (r *approvalRepository) GetTicketByIDForUpdate(id uuid.UUID) (*model.ApprovalTicket, error) {
	var ticket model.ApprovalTicket
	err := r.db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&ticket).Error
	if err != nil {
		return nil, err
	}
	return &ticket, nil
}

func (r *approvalRepository) UpdateTicket(ticket *model.ApprovalTicket) error {
	return r.db.Save(ticket).Error
}

func (r *approvalRepository) ListTicketsByProject(projectID uuid.UUID, status string, page, pageSize int) ([]model.ApprovalTicket, int64, error) {
	var tickets []model.ApprovalTicket
	var total int64

	query := r.db.Model(&model.ApprovalTicket{}).Where("project_id = ?", projectID)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Preload("Records").Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&tickets).Error
	if err != nil {
		return nil, 0, err
	}

	return tickets, total, nil
}

func (r *approvalRepository) ListTicketsBySubmitter(submitterID uuid.UUID, page, pageSize int) ([]model.ApprovalTicket, int64, error) {
	var tickets []model.ApprovalTicket
	var total int64

	query := r.db.Model(&model.ApprovalTicket{}).Where("submitter_id = ?", submitterID)
	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Preload("Records").Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&tickets).Error
	if err != nil {
		return nil, 0, err
	}

	return tickets, total, nil
}

func (r *approvalRepository) ListTicketsByApprover(approverID uuid.UUID, page, pageSize int) ([]model.ApprovalTicket, int64, error) {
	var tickets []model.ApprovalTicket
	var total int64

	// 查询待审批且非本人提交的单据
	query := r.db.Model(&model.ApprovalTicket{}).
		Where("status = ? AND submitter_id <> ?", "pending", approverID)
	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Preload("Records").Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&tickets).Error
	if err != nil {
		return nil, 0, err
	}

	return tickets, total, nil
}

func (r *approvalRepository) ListExpiredPending(before time.Time, page, pageSize int) ([]model.ApprovalTicket, error) {
	var tickets []model.ApprovalTicket
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 100
	}
	if pageSize > 500 {
		pageSize = 500
	}
	err := r.db.Preload("Records").
		Where("status = ? AND created_at <= ?", "pending", before).
		Order("created_at ASC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&tickets).Error
	return tickets, err
}

func (r *approvalRepository) CreateRecord(record *model.ApprovalRecord) error {
	return r.db.Create(record).Error
}

func (r *approvalRepository) ListRecordsByTicket(ticketID uuid.UUID) ([]model.ApprovalRecord, error) {
	var records []model.ApprovalRecord
	err := r.db.Where("ticket_id = ?", ticketID).Order("action_at ASC").Find(&records).Error
	if err != nil {
		return nil, err
	}
	return records, nil
}

func (r *approvalRepository) CreateNotificationLog(log *model.ApprovalNotificationLog) error {
	return r.db.Create(log).Error
}

func (r *approvalRepository) ListNotificationLogs(ticketID uuid.UUID) ([]model.ApprovalNotificationLog, error) {
	var logs []model.ApprovalNotificationLog
	err := r.db.Where("ticket_id = ?", ticketID).Order("created_at DESC").Find(&logs).Error
	return logs, err
}
