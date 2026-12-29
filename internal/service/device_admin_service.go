package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/repository"
)

var deviceDimensionColumns = map[string]string{
	"manufacturer": "manufacturer",
	"brand":        "brand",
	"model":        "model",
	"os":           "os",
	"os_version":   "os_version",
	"rom_version":  "rom_version",
	"app_version":  "app_version",
}

func (s *deviceService) List(ctx context.Context, filters DeviceListFilters) ([]model.Device, int64, error) {
	onlineFrom := s.onlineThreshold()
	devices, total, err := s.repo.Device.List(s.toRepoQuery(filters, onlineFrom))
	if err != nil {
		return nil, 0, err
	}
	for i := range devices {
		devices[i].Online = devices[i].LastSeenAt != nil && !devices[i].LastSeenAt.Before(onlineFrom)
	}
	return devices, total, nil
}

func (s *deviceService) GetByID(ctx context.Context, id uuid.UUID) (*model.Device, error) {
	device, err := s.repo.Device.GetByID(id)
	if err != nil {
		return nil, err
	}
	onlineFrom := s.onlineThreshold()
	device.Online = device.LastSeenAt != nil && !device.LastSeenAt.Before(onlineFrom)
	return device, nil
}

func (s *deviceService) UpdateStatus(ctx context.Context, id uuid.UUID, status string) (*model.Device, error) {
	if status != "registered" && status != "disabled" {
		return nil, fmt.Errorf("%w: status must be registered or disabled", ErrInvalidParam)
	}
	if err := s.repo.Device.UpdateStatus(id, status); err != nil {
		return nil, err
	}
	return s.GetByID(ctx, id)
}

func (s *deviceService) Delete(ctx context.Context, id uuid.UUID, hard bool) error {
	if hard {
		return s.repo.Device.DeleteHard(id)
	}
	return s.repo.Device.SoftDelete(id)
}

func (s *deviceService) Stats(ctx context.Context, filters DeviceStatsFilters) (*DeviceStats, error) {
	if filters.ProjectID == uuid.Nil {
		return nil, fmt.Errorf("%w: project_id is required", ErrInvalidParam)
	}
	now := time.Now().UTC()
	onlineFrom := now.Add(-time.Duration(s.cfg.Telemetry.OnlineThresholdMinutes) * time.Minute)
	projectID := filters.ProjectID
	query := DeviceListFilters{ProjectID: &projectID, Environment: filters.Environment, Status: "registered"}
	counts, err := s.repo.Device.Stats(
		s.toRepoQuery(query, onlineFrom),
		onlineFrom,
		now.Add(-24*time.Hour),
		now.Add(-7*24*time.Hour),
		now.Add(-30*24*time.Hour),
		now.Add(-7*24*time.Hour),
	)
	if err != nil {
		return nil, err
	}
	events24h, err := s.repo.Device.CountEventsSince(filters.ProjectID, filters.Environment, now.Add(-24*time.Hour))
	if err != nil {
		return nil, err
	}
	stats := &DeviceStats{
		ProjectID:              filters.ProjectID,
		Environment:            filters.Environment,
		TotalRegistered:        counts.Total,
		OnlineDevices:          counts.Online,
		Active1d:               counts.Active24h,
		Active7d:               counts.Active7d,
		Active30d:              counts.Active30d,
		NewDevices7d:           counts.New7d,
		Events24h:              events24h,
		OnlineThresholdMinutes: s.cfg.Telemetry.OnlineThresholdMinutes,
		GeneratedAt:            now,
	}
	if counts.Total > 0 {
		stats.SurvivalRate = roundFloat(float64(counts.Online) * 100 / float64(counts.Total))
	}
	return stats, nil
}

func (s *deviceService) DimensionStats(ctx context.Context, filters DeviceDimensionFilters) ([]DeviceDimensionStat, error) {
	if filters.ProjectID == uuid.Nil {
		return nil, fmt.Errorf("%w: project_id is required", ErrInvalidParam)
	}
	column, ok := deviceDimensionColumns[filters.Dimension]
	if !ok {
		return nil, fmt.Errorf("%w: unsupported device dimension", ErrInvalidParam)
	}
	topN := filters.TopN
	if topN <= 0 {
		topN = 20
	}
	now := time.Now().UTC()
	rows, err := s.repo.Device.DimensionStats(
		filters.ProjectID,
		filters.Environment,
		column,
		now.Add(-time.Duration(s.cfg.Telemetry.OnlineThresholdMinutes)*time.Minute),
		now.Add(-7*24*time.Hour),
		now.Add(-24*time.Hour),
		topN,
	)
	if err != nil {
		return nil, err
	}
	var total int64
	for _, row := range rows {
		total += row.Devices
	}
	stats := make([]DeviceDimensionStat, 0, len(rows))
	for _, row := range rows {
		percentage := 0.0
		if total > 0 {
			percentage = roundFloat(float64(row.Devices) * 100 / float64(total))
		}
		stats = append(stats, DeviceDimensionStat{
			Value: row.Value, Devices: row.Devices, Online: row.Online,
			Active7d: row.Active7d, Events24h: row.Events24h, Percentage: percentage,
		})
	}
	return stats, nil
}

func (s *deviceService) ListEvents(ctx context.Context, filters DeviceEventFilters) (*DeviceEventPage, error) {
	if filters.ProjectID == uuid.Nil {
		return nil, fmt.Errorf("%w: project_id is required", ErrInvalidParam)
	}
	end := time.Now().UTC()
	start := end.Add(-24 * time.Hour)
	if filters.StartTime != nil {
		start = *filters.StartTime
	}
	if filters.EndTime != nil {
		end = *filters.EndTime
	}
	if !start.Before(end) {
		return nil, fmt.Errorf("%w: start_time must be before end_time", ErrInvalidParam)
	}
	if end.Sub(start) > 30*24*time.Hour {
		return nil, fmt.Errorf("%w: event query range must not exceed 30 days", ErrInvalidParam)
	}
	limit := filters.Limit
	if limit <= 0 {
		limit = 50
	}
	items, hasMore, err := s.repo.Device.ListEvents(repository.DeviceEventQuery{
		ProjectID:   filters.ProjectID,
		Environment: filters.Environment,
		DeviceID:    filters.DeviceID,
		EventName:   filters.EventName,
		StartTime:   start,
		EndTime:     end,
		BeforeTime:  filters.BeforeTime,
		BeforeID:    filters.BeforeID,
		Limit:       limit,
	})
	if err != nil {
		return nil, err
	}
	return &DeviceEventPage{Items: items, HasMore: hasMore, StartTime: start, EndTime: end}, nil
}

func (s *deviceService) GetEvent(ctx context.Context, id uuid.UUID, eventTime time.Time) (*model.DeviceEvent, error) {
	return s.repo.Device.GetEvent(id, eventTime)
}

func (s *deviceService) onlineThreshold() time.Time {
	return time.Now().UTC().Add(-time.Duration(s.cfg.Telemetry.OnlineThresholdMinutes) * time.Minute)
}

func (s *deviceService) toRepoQuery(filters DeviceListFilters, onlineFrom time.Time) repository.DeviceListQuery {
	return repository.DeviceListQuery{
		ProjectID:    filters.ProjectID,
		Environment:  filters.Environment,
		AppID:        filters.AppID,
		Status:       filters.Status,
		DeviceID:     filters.DeviceID,
		Search:       filters.Search,
		OnlineOnly:   filters.OnlineOnly,
		OnlineFrom:   &onlineFrom,
		CreatedFrom:  filters.CreatedFrom,
		CreatedTo:    filters.CreatedTo,
		LastSeenFrom: filters.LastSeenFrom,
		LastSeenTo:   filters.LastSeenTo,
		Page:         positive(filters.Page, 1),
		PageSize:     boundedPageSize(filters.PageSize),
	}
}

func positive(value, fallback int) int {
	if value < 1 {
		return fallback
	}
	return value
}

func boundedPageSize(value int) int {
	if value < 1 {
		return 20
	}
	if value > 100 {
		return 100
	}
	return value
}
