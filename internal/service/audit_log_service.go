package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/config"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/repository"
	"gorm.io/gorm"
)

type AuditLogFilter struct {
	StartTime    time.Time
	EndTime      time.Time
	ActorID      *uuid.UUID
	Action       string
	ResourceType string
	ResourceID   *uuid.UUID
	Limit        int
}

type AuditExport struct {
	Filename string
	MIME     string
	Content  []byte
	RowCount int
}

type AuditLogService interface {
	Create(log *model.AuditLog) error
	GetByID(id uuid.UUID) (*model.AuditLog, error)
	ListByActor(actorID uuid.UUID, page, pageSize int) ([]model.AuditLog, int64, error)
	ListByResource(resourceType string, resourceID uuid.UUID, page, pageSize int) ([]model.AuditLog, int64, error)
	List(page, pageSize int) ([]model.AuditLog, int64, error)
	Search(ctx context.Context, filter AuditLogFilter) ([]model.AuditLog, error)
	Export(ctx context.Context, filter AuditLogFilter) (*AuditExport, error)
	Configuration() (retentionDays int, maxExportRows int)
	StartMaintenance(ctx context.Context) error
}

type auditLogService struct {
	repo *repository.Repository
	cfg  *config.Config
}

func NewAuditLogService(repo *repository.Repository, cfg *config.Config) AuditLogService {
	return &auditLogService{repo: repo, cfg: cfg}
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

func (s *auditLogService) Search(ctx context.Context, filter AuditLogFilter) ([]model.AuditLog, error) {
	limit := s.exportLimit(filter.Limit)
	query := s.auditQuery(ctx, filter).Limit(limit + 1)
	var logs []model.AuditLog
	if err := query.Find(&logs).Error; err != nil {
		return nil, err
	}
	return logs, nil
}

func (s *auditLogService) Export(ctx context.Context, filter AuditLogFilter) (*AuditExport, error) {
	logs, err := s.Search(ctx, filter)
	if err != nil {
		return nil, err
	}
	truncated := len(logs) > s.exportLimit(filter.Limit)
	if truncated {
		logs = logs[:s.exportLimit(filter.Limit)]
	}
	var builder strings.Builder
	builder.WriteString("id,actor_id,action,resource_type,resource_id,created_at,ip_address,user_agent,before_snapshot,after_snapshot\n")
	for _, log := range logs {
		fields := []string{
			log.ID.String(), log.ActorID.String(), csvValue(log.Action), log.ResourceType, csvValue(log.ResourceID.String()),
			log.CreatedAt.UTC().Format(time.RFC3339), csvValue(log.IPAddress), csvValue(log.UserAgent),
			csvValue(string(mustJSON(log.BeforeSnapshot))), csvValue(string(mustJSON(log.AfterSnapshot))),
		}
		builder.WriteString(strings.Join(fields, ","))
		builder.WriteByte('\n')
	}
	return &AuditExport{
		Filename: fmt.Sprintf("audit_logs_%s.csv", time.Now().UTC().Format("20060102_150405")),
		MIME:     "text/csv; charset=utf-8",
		Content:  []byte(builder.String()),
		RowCount: len(logs),
	}, nil
}

func (s *auditLogService) Configuration() (int, int) {
	if s.cfg == nil {
		return 180, 10000
	}
	return s.cfg.Audit.RetentionDays, s.cfg.Audit.MaxExportRows
}

func (s *auditLogService) StartMaintenance(ctx context.Context) error {
	go func() {
		s.runMaintenance(ctx)
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.runMaintenance(ctx)
			}
		}
	}()
	return nil
}

func (s *auditLogService) runMaintenance(ctx context.Context) {
	retentionDays, _ := s.Configuration()
	before := time.Now().UTC().AddDate(0, 0, -retentionDays)
	result := s.repo.DB().WithContext(ctx).Where("created_at < ?", before).Delete(&model.AuditLog{})
	if result.Error != nil {
		return
	}
}

func (s *auditLogService) auditQuery(ctx context.Context, filter AuditLogFilter) *gorm.DB {
	query := s.repo.DB().WithContext(ctx).Model(&model.AuditLog{}).Order("created_at DESC")
	if !filter.StartTime.IsZero() {
		query = query.Where("created_at >= ?", filter.StartTime.UTC())
	}
	if !filter.EndTime.IsZero() {
		query = query.Where("created_at < ?", filter.EndTime.UTC())
	}
	if filter.ActorID != nil && *filter.ActorID != uuid.Nil {
		query = query.Where("actor_id = ?", *filter.ActorID)
	}
	if filter.Action != "" {
		query = query.Where("action = ?", filter.Action)
	}
	if filter.ResourceType != "" {
		query = query.Where("resource_type = ?", filter.ResourceType)
	}
	if filter.ResourceID != nil && *filter.ResourceID != uuid.Nil {
		query = query.Where("resource_id = ?", *filter.ResourceID)
	}
	return query
}

func (s *auditLogService) exportLimit(requested int) int {
	_, maxRows := s.Configuration()
	if requested <= 0 || requested > maxRows {
		return maxRows
	}
	return requested
}

func csvValue(value string) string {
	if strings.ContainsAny(value, ",\n\"") {
		return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`
	}
	return value
}

func sortedAuditKeys(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
