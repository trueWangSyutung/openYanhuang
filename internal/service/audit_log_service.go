package service

import (
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/repository"
)

// AuditLogService 审计日志服务接口
type AuditLogService interface {
	Create(log *model.AuditLog) error
	GetByID(id uuid.UUID) (*model.AuditLog, error)
	ListByActor(actorID uuid.UUID, page, pageSize int) ([]model.AuditLog, int64, error)
	ListByResource(resourceType string, resourceID uuid.UUID, page, pageSize int) ([]model.AuditLog, int64, error)
	List(page, pageSize int) ([]model.AuditLog, int64, error)
}

type auditLogService struct {
	repo *repository.Repository
}

func NewAuditLogService(repo *repository.Repository) AuditLogService {
	return &auditLogService{repo: repo}
}

func (s *auditLogService) Create(log *model.AuditLog) error {
	return s.repo.AuditLog.Create(log)
}

func (s *auditLogService) GetByID(id uuid.UUID) (*model.AuditLog, error) {
	return s.repo.AuditLog.GetByID(id)
}

func (s *auditLogService) ListByActor(actorID uuid.UUID, page, pageSize int) ([]model.AuditLog, int64, error) {
	return s.repo.AuditLog.ListByActor(actorID, page, pageSize)
}

func (s *auditLogService) ListByResource(resourceType string, resourceID uuid.UUID, page, pageSize int) ([]model.AuditLog, int64, error) {
	return s.repo.AuditLog.ListByResource(resourceType, resourceID, page, pageSize)
}

func (s *auditLogService) List(page, pageSize int) ([]model.AuditLog, int64, error) {
	return s.repo.AuditLog.List(page, pageSize)
}
