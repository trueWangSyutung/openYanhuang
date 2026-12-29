package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
)

var deviceEventNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}$`)

func (s *deviceService) ReportEvents(ctx context.Context, req EventReportRequest) (*EventReportResult, error) {
	if err := s.validateProjectEnv(req.ProjectID, req.Environment); err != nil {
		return nil, err
	}
	app, err := s.validateApp(ctx, req.ProjectID, req.AppKey, req.PackageName)
	if err != nil {
		return nil, err
	}
	if err := validateDeviceID(req.DeviceID); err != nil {
		return nil, err
	}
	device, err := s.loadRegisteredDevice(req.ProjectID, req.Environment, req.DeviceID)
	if err != nil {
		return nil, err
	}
	events, err := s.validateEvents(app, device, req)
	if err != nil {
		return nil, err
	}
	changed := false
	if req.AppVersion != "" && device.AppVersion != req.AppVersion {
		device.AppVersion = truncate(req.AppVersion, 64)
		changed = true
	}
	if req.Manufacturer != "" && device.Manufacturer != req.Manufacturer {
		device.Manufacturer = truncate(req.Manufacturer, 64)
		changed = true
	}
	if req.ROMVersion != "" && device.ROMVersion != req.ROMVersion {
		device.ROMVersion = truncate(req.ROMVersion, 64)
		changed = true
	}
	if changed {
		if err := s.repo.Device.Update(device); err != nil {
			slog.Warn("device_profile_update_failed", "device_id", device.ID, "error", err)
		}
	}
	inserted, err := s.repo.Device.CreateEvents(events)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Device.IncrementEventStats(device.ID, inserted, time.Now().UTC()); err != nil {
		slog.Warn("device_event_stats_update_failed", "device_id", device.ID, "error", err)
	}
	return &EventReportResult{Accepted: int(inserted), Duplicate: len(events) - int(inserted)}, nil
}

func (s *deviceService) validateEvents(app *model.App, device *model.Device, req EventReportRequest) ([]model.DeviceEvent, error) {
	if len(req.Events) == 0 {
		return nil, fmt.Errorf("%w: events is required", ErrInvalidParam)
	}
	if len(req.Events) > s.cfg.Telemetry.MaxEventsPerBatch {
		return nil, ErrTooManyEvents
	}
	now := time.Now().UTC()
	retentionStart := now.AddDate(0, 0, -s.cfg.Telemetry.EventRetentionDays)
	maxFuture := now.Add(time.Hour)
	events := make([]model.DeviceEvent, 0, len(req.Events))
	for index, item := range req.Events {
		event, err := s.buildDeviceEvent(app, device, item, index, now, retentionStart, maxFuture)
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, nil
}

func (s *deviceService) buildDeviceEvent(
	app *model.App,
	device *model.Device,
	item TrackEventRequest,
	index int,
	now time.Time,
	retentionStart time.Time,
	maxFuture time.Time,
) (model.DeviceEvent, error) {
	if !deviceEventNamePattern.MatchString(item.Name) {
		return model.DeviceEvent{}, fmt.Errorf("%w: event_name is invalid at index %d", ErrInvalidParam, index)
	}
	eventTime, err := parseEventTime(item.Time, now)
	if err != nil {
		return model.DeviceEvent{}, fmt.Errorf("%w: %s", ErrInvalidParam, err.Error())
	}
	if eventTime.Before(retentionStart) || eventTime.After(maxFuture) {
		return model.DeviceEvent{}, fmt.Errorf("%w: event_time is outside the accepted collection window at index %d", ErrInvalidParam, index)
	}
	if len(item.Properties) > s.cfg.Telemetry.MaxPropertiesPerEvent {
		return model.DeviceEvent{}, fmt.Errorf("%w: properties exceeds max %d keys at index %d", ErrInvalidParam, s.cfg.Telemetry.MaxPropertiesPerEvent, index)
	}
	payload, payloadBytes, err := s.parseEventProperties(item.Properties, index)
	if err != nil {
		return model.DeviceEvent{}, err
	}
	eventID := normalizeEventID(item.EventID)
	return model.DeviceEvent{
		ID:           uuid.New(),
		EventID:      eventID,
		ProjectID:    app.ProjectID,
		AppID:        app.ID,
		DeviceID:     device.DeviceID,
		Environment:  device.Environment,
		EventName:    item.Name,
		EventTime:    eventTime,
		Payload:      payload,
		PayloadBytes: payloadBytes,
		IngestedAt:   now,
	}, nil
}

func parseEventTime(value string, fallback time.Time) (time.Time, error) {
	if value == "" {
		return fallback, nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("event_time must be RFC3339")
	}
	return parsed.UTC(), nil
}

func (s *deviceService) parseEventProperties(properties map[string]json.RawMessage, index int) (model.JSON, int64, error) {
	payload := make(model.JSON, len(properties))
	var payloadBytes int64
	for key, raw := range properties {
		if key == "" || len([]rune(key)) > 128 {
			return nil, 0, fmt.Errorf("%w: property key length must be between 1 and 128 at index %d", ErrInvalidParam, index)
		}
		if len(raw) > s.cfg.Telemetry.MaxEventValueBytes {
			return nil, 0, fmt.Errorf("%w: property value for %q exceeds %d bytes", ErrEventValueTooLarge, key, s.cfg.Telemetry.MaxEventValueBytes)
		}
		payloadBytes += int64(len(raw))
		payload[key] = json.RawMessage(raw)
	}
	return payload, payloadBytes, nil
}

func normalizeEventID(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || len([]rune(value)) > 128 {
		return uuid.NewString()
	}
	return value
}

func roundFloat(value float64) float64 {
	return float64(int(value*100+0.5)) / 100
}
