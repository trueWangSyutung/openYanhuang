package service

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/config"
	"github.com/yanhuang/yanhuang/internal/model"
)

func defaultTelemetryConfig() *config.Config {
	return &config.Config{
		Telemetry: config.TelemetryConfig{
			OnlineThresholdMinutes: 5,
			TouchThrottleSeconds:   60,
			EventRetentionDays:     90,
			MaxEventValueBytes:     10 * 1024 * 1024,
			MaxEventsPerBatch:      100,
			MaxPropertiesPerEvent:  100,
		},
	}
}

func TestValidateEventsAcceptsKeyValuePayload(t *testing.T) {
	s := &deviceService{cfg: defaultTelemetryConfig()}
	app := &model.App{
		BaseModel: model.BaseModel{ID: uuid.New()},
		ProjectID: uuid.New(),
	}
	device := &model.Device{
		BaseModel:   model.BaseModel{ID: uuid.New()},
		ProjectID:   app.ProjectID,
		Environment: "production",
		DeviceID:    "device-1",
	}
	eventTime := time.Now().UTC().Format(time.RFC3339Nano)
	events, err := s.validateEvents(app, device, EventReportRequest{
		Events: []TrackEventRequest{{
			EventID: "event-1",
			Name:    "checkout.completed",
			Time:    eventTime,
			Properties: map[string]json.RawMessage{
				"count":  json.RawMessage("3"),
				"basket": json.RawMessage(`{"items":["a","b"]}`),
			},
		}},
	})
	if err != nil {
		t.Fatalf("validateEvents failed: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected one event, got %d", len(events))
	}
	if events[0].EventID != "event-1" {
		t.Fatalf("unexpected event_id: %s", events[0].EventID)
	}
	if events[0].PayloadBytes == 0 {
		t.Fatal("expected payload bytes to be recorded")
	}
	if events[0].ProjectID != app.ProjectID || events[0].AppID != app.ID {
		t.Fatal("event app/project association is incorrect")
	}
}

func TestValidateEventsRejectsOversizedValue(t *testing.T) {
	cfg := defaultTelemetryConfig()
	cfg.Telemetry.MaxEventValueBytes = 10
	s := &deviceService{cfg: cfg}
	app := &model.App{BaseModel: model.BaseModel{ID: uuid.New()}}
	device := &model.Device{BaseModel: model.BaseModel{ID: uuid.New()}, DeviceID: "device-1"}
	_, err := s.validateEvents(app, device, EventReportRequest{
		Events: []TrackEventRequest{{
			Name:       "valid.event",
			Properties: map[string]json.RawMessage{"payload": json.RawMessage(strings.Repeat("x", 11))},
		}},
	})
	if !errors.Is(err, ErrEventValueTooLarge) {
		t.Fatalf("expected ErrEventValueTooLarge, got %v", err)
	}
}

func TestValidateEventsRejectsOversizedBatch(t *testing.T) {
	cfg := defaultTelemetryConfig()
	cfg.Telemetry.MaxEventsPerBatch = 2
	s := &deviceService{cfg: cfg}
	app := &model.App{BaseModel: model.BaseModel{ID: uuid.New()}}
	device := &model.Device{BaseModel: model.BaseModel{ID: uuid.New()}, DeviceID: "device-1"}
	events := []TrackEventRequest{{Name: "one"}, {Name: "two"}, {Name: "three"}}
	_, err := s.validateEvents(app, device, EventReportRequest{Events: events})
	if !errors.Is(err, ErrTooManyEvents) {
		t.Fatalf("expected ErrTooManyEvents, got %v", err)
	}
}

func TestValidateEventsRejectsInvalidName(t *testing.T) {
	s := &deviceService{cfg: defaultTelemetryConfig()}
	app := &model.App{BaseModel: model.BaseModel{ID: uuid.New()}}
	device := &model.Device{BaseModel: model.BaseModel{ID: uuid.New()}, DeviceID: "device-1"}
	_, err := s.validateEvents(app, device, EventReportRequest{Events: []TrackEventRequest{{Name: "bad name"}}})
	if !errors.Is(err, ErrInvalidParam) {
		t.Fatalf("expected ErrInvalidParam, got %v", err)
	}
}

func TestValidateEventsRejectsFutureEvent(t *testing.T) {
	s := &deviceService{cfg: defaultTelemetryConfig()}
	app := &model.App{BaseModel: model.BaseModel{ID: uuid.New()}}
	device := &model.Device{BaseModel: model.BaseModel{ID: uuid.New()}, DeviceID: "device-1"}
	_, err := s.validateEvents(app, device, EventReportRequest{
		Events: []TrackEventRequest{{
			Name: "future.event",
			Time: time.Now().UTC().Add(2 * time.Hour).Format(time.RFC3339Nano),
		}},
	})
	if !errors.Is(err, ErrInvalidParam) {
		t.Fatalf("expected ErrInvalidParam, got %v", err)
	}
}
