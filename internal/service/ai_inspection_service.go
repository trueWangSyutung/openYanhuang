package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/ai"
	"github.com/yanhuang/yanhuang/internal/model"
	"gorm.io/gorm"
)

func (s *aiService) StartMaintenance(ctx context.Context) error {
	if !s.cfg.AI.Enabled || !s.cfg.AI.InspectionEnabled {
		return nil
	}
	go func() {
		ticker := time.NewTicker(time.Duration(s.cfg.AI.InspectionIntervalMinutes) * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if _, err := s.RunInspection(ctx); err != nil {
					slog.Warn("ai_inspection_failed", "error", err)
				}
			}
		}
	}()
	return nil
}

func (s *aiService) ListInspectionAlerts(projectID *uuid.UUID, page, pageSize int) ([]model.AIInspectionAlert, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	query := s.repo.DB().Model(&model.AIInspectionAlert{})
	if projectID != nil && *projectID != uuid.Nil {
		query = query.Where("project_id = ?", *projectID)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var alerts []model.AIInspectionAlert
	err := query.Order("last_seen_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&alerts).Error
	return alerts, total, err
}

func (s *aiService) RunInspection(ctx context.Context) (*AIInspectionRunResult, error) {
	if !s.cfg.AI.Enabled || !s.cfg.AI.InspectionEnabled {
		return nil, fmt.Errorf("%w: AI inspection is disabled", ErrForbidden)
	}
	result := &AIInspectionRunResult{At: time.Now().UTC()}
	var projects []model.Project
	if err := s.repo.DB().Limit(50).Find(&projects).Error; err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	silence := now.Add(time.Duration(s.cfg.AI.InspectionSilenceMinutes) * time.Minute)
	for _, project := range projects {
		if ctx.Err() != nil {
			return result, ctx.Err()
		}
		result.Checked++
		current, previous, err := s.eventVolume(project.ID, now)
		if err != nil {
			slog.Warn("ai_inspection_metric_failed", "project_id", project.ID, "error", err)
			continue
		}
		if previous == 0 && current < 10 {
			continue
		}
		var change float64
		if previous > 0 {
			change = float64(current-previous) / float64(previous) * 100
		} else {
			change = 100
		}
		if change >= 0 && change < s.cfg.AI.InspectionThreshold {
			continue
		}
		if change < 0 && -change < s.cfg.AI.InspectionThreshold {
			continue
		}
		fingerprint := fmt.Sprintf("%s:events_anomaly", project.ID.String())
		var existing model.AIInspectionAlert
		err = s.repo.DB().Where("fingerprint = ?", fingerprint).First(&existing).Error
		if err == nil && existing.SilenceUntil != nil && existing.SilenceUntil.After(now) {
			result.Silenced++
			continue
		}
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			continue
		}
		attribution := s.inspectionAttribution(ctx, project, current, previous, change)
		severity := "warning"
		if change <= -50 || change >= 100 {
			severity = "critical"
		}
		details := model.JSON{
			"events_current_24h": current, "events_previous_24h": previous,
			"change_percent": roundFloat(change), "threshold_percent": s.cfg.AI.InspectionThreshold,
		}
		if existing.ID == uuid.Nil {
			existing = model.AIInspectionAlert{
				ProjectID: project.ID, Category: "event_volume", Fingerprint: fingerprint,
				Severity: severity, Summary: fmt.Sprintf("项目 %s 24 小时事件量变化 %.1f%%", project.Name, change),
				Attribution: attribution, Details: details, Status: "open",
				FirstSeenAt: now, LastSeenAt: now, SilenceUntil: &silence,
			}
			if err := s.repo.DB().Create(&existing).Error; err != nil {
				continue
			}
		} else {
			existing.Severity = severity
			existing.Summary = fmt.Sprintf("项目 %s 24 小时事件量变化 %.1f%%", project.Name, change)
			existing.Attribution = attribution
			existing.Details = details
			existing.LastSeenAt = now
			existing.Status = "open"
			existing.SilenceUntil = &silence
			if err := s.repo.DB().Save(&existing).Error; err != nil {
				continue
			}
		}
		result.Alerts++
		if s.notifyInspection(existing) {
			nowCopy := now
			existing.NotifiedAt = &nowCopy
			_ = s.repo.DB().Model(&existing).Update("notified_at", nowCopy).Error
			result.Sent++
		}
	}
	return result, nil
}

func (s *aiService) eventVolume(projectID uuid.UUID, now time.Time) (int64, int64, error) {
	var current, previous int64
	err := s.repo.DB().Raw(`SELECT
  COUNT(*) FILTER (WHERE event_time >= ? AND event_time < ?) AS current_count,
  COUNT(*) FILTER (WHERE event_time >= ? AND event_time < ?) AS previous_count
FROM device_events WHERE project_id = ?`,
		now.Add(-24*time.Hour), now, now.Add(-48*time.Hour), now.Add(-24*time.Hour), projectID).Row().Scan(&current, &previous)
	return current, previous, err
}

func (s *aiService) inspectionAttribution(ctx context.Context, project model.Project, current, previous int64, change float64) string {
	messages := []ai.ChatMessage{
		{Role: "system", Content: "你是平台巡检助手。根据指标变化用简短中文给出可能原因和排查建议，不超过 200 字。"},
		{Role: "user", Content: fmt.Sprintf("项目：%s\n当前24小时事件量：%d\n前24小时事件量：%d\n变化：%.1f%%", project.Name, current, previous, change)},
	}
	result, err := s.callChat(ctx, "inspection", uuid.Nil, &project.ID, uuid.Nil, messages, false)
	if err != nil || strings.TrimSpace(result.Content) == "" {
		direction := "上升"
		if change < 0 {
			direction = "下降"
		}
		return fmt.Sprintf("事件量%s %.1f%%（当前 %d，前值 %d）。建议检查 SDK 版本、埋点发布、设备在线率与通知渠道状态。", direction, change, current, previous)
	}
	return result.Content
}

func (s *aiService) notifyInspection(alert model.AIInspectionAlert) bool {
	if s.notify == nil {
		return false
	}
	channels, _, err := s.repo.Notification.ListByProject(alert.ProjectID, 1, 100)
	if err != nil || len(channels) == 0 {
		return false
	}
	ids := make([]uuid.UUID, 0, len(channels))
	for _, channel := range channels {
		if channel.Enabled {
			ids = append(ids, channel.ID)
		}
	}
	if len(ids) == 0 {
		return false
	}
	body := fmt.Sprintf("%s\n\n归因建议：%s", alert.Summary, alert.Attribution)
	results := s.notify.Send(alert.ProjectID, ids, "ai.inspection", "YanHuang AI 巡检告警", body)
	for _, result := range results {
		if result.Status != "sent" {
			return false
		}
	}
	return true
}
