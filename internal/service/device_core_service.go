package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/config"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/repository"
	"gorm.io/gorm"
)

type deviceService struct {
	repo   *repository.Repository
	cfg    *config.Config
	access AccessService
}

func NewDeviceService(repo *repository.Repository, cfg *config.Config, access AccessService) DeviceService {
	return &deviceService{repo: repo, cfg: cfg, access: access}
}

func (s *deviceService) Register(ctx context.Context, req DeviceRegistrationRequest) (*model.Device, error) {
	if err := s.validateProjectEnv(req.ProjectID, req.Environment); err != nil {
		return nil, err
	}
	if !req.Consent {
		return nil, ErrConsentRequired
	}
	app, err := s.validateApp(ctx, req.ProjectID, req.AppKey, req.PackageName)
	if err != nil {
		return nil, err
	}
	if err := validateDeviceID(req.DeviceID); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	device, err := s.repo.Device.GetByExternalID(req.ProjectID, req.Environment, req.DeviceID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		device = &model.Device{
			ProjectID:      req.ProjectID,
			Environment:    req.Environment,
			DeviceID:       req.DeviceID,
			AppID:          app.ID,
			Manufacturer:   truncate(req.Manufacturer, 64),
			Brand:          truncate(req.Brand, 64),
			Model:          truncate(req.Model, 128),
			OS:             truncate(req.OS, 32),
			OSVersion:      truncate(req.OSVersion, 64),
			ROMVersion:     truncate(req.ROMVersion, 64),
			AppVersion:     truncate(req.AppVersion, 64),
			Status:         "registered",
			ConsentGranted: true,
			FirstSeenAt:    now,
			LastSeenAt:     &now,
		}
		if err := s.repo.Device.Create(device); err != nil {
			return nil, err
		}
		return device, nil
	}
	if err != nil {
		return nil, err
	}
	if device.Status == "disabled" {
		return nil, ErrDeviceDisabled
	}

	device.AppID = app.ID
	device.ConsentGranted = true
	device.Status = "registered"
	device.Manufacturer = firstNonEmpty(truncate(req.Manufacturer, 64), device.Manufacturer)
	device.Brand = firstNonEmpty(truncate(req.Brand, 64), device.Brand)
	device.Model = firstNonEmpty(truncate(req.Model, 128), device.Model)
	device.OS = firstNonEmpty(truncate(req.OS, 32), device.OS)
	device.OSVersion = firstNonEmpty(truncate(req.OSVersion, 64), device.OSVersion)
	device.ROMVersion = firstNonEmpty(truncate(req.ROMVersion, 64), device.ROMVersion)
	device.AppVersion = firstNonEmpty(truncate(req.AppVersion, 64), device.AppVersion)
	device.LastSeenAt = &now
	device.DeletedAt = gorm.DeletedAt{}
	if err := s.repo.Device.Update(device); err != nil {
		return nil, err
	}
	return device, nil
}

func (s *deviceService) Heartbeat(ctx context.Context, req DeviceHeartbeatRequest) (*model.Device, error) {
	if err := s.validateProjectEnv(req.ProjectID, req.Environment); err != nil {
		return nil, err
	}
	if _, err := s.validateApp(ctx, req.ProjectID, req.AppKey, req.PackageName); err != nil {
		return nil, err
	}
	if err := validateDeviceID(req.DeviceID); err != nil {
		return nil, err
	}
	device, err := s.loadRegisteredDevice(req.ProjectID, req.Environment, req.DeviceID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	device.LastSeenAt = &now
	if err := s.repo.Device.Update(device); err != nil {
		return nil, err
	}
	return device, nil
}

func (s *deviceService) Touch(projectID uuid.UUID, environment, deviceID string, now time.Time) error {
	if projectID == uuid.Nil || environment == "" || deviceID == "" {
		return nil
	}
	olderThan := now.Add(-time.Duration(s.cfg.Telemetry.TouchThrottleSeconds) * time.Second)
	_, err := s.repo.Device.Touch(projectID, environment, deviceID, now, olderThan)
	return err
}

func (s *deviceService) validateProjectEnv(projectID uuid.UUID, environment string) error {
	if projectID == uuid.Nil {
		return fmt.Errorf("%w: project_id is required", ErrInvalidParam)
	}
	if environment == "" || len([]rune(environment)) > 32 {
		return fmt.Errorf("%w: environment is required and must be no longer than 32 characters", ErrInvalidParam)
	}
	return nil
}

func (s *deviceService) validateApp(ctx context.Context, projectID uuid.UUID, appKey, packageName string) (*model.App, error) {
	if appKey == "" || packageName == "" {
		return nil, ErrInvalidApp
	}
	app, err := s.repo.App.ValidateAppInProject(projectID, appKey, packageName)
	if err != nil {
		return nil, ErrInvalidApp
	}
	return app, nil
}

func (s *deviceService) loadRegisteredDevice(projectID uuid.UUID, environment, deviceID string) (*model.Device, error) {
	device, err := s.repo.Device.GetByExternalID(projectID, environment, deviceID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrDeviceNotRegistered
	}
	if err != nil {
		return nil, err
	}
	if device.Status == "disabled" || !device.ConsentGranted {
		return nil, ErrDeviceDisabled
	}
	return device, nil
}

func validateDeviceID(deviceID string) error {
	if deviceID == "" || len([]rune(deviceID)) > 128 {
		return fmt.Errorf("%w: device_id is required and must be no longer than 128 characters", ErrInvalidParam)
	}
	return nil
}

func truncate(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

func firstNonEmpty(primary, fallback string) string {
	if primary != "" {
		return primary
	}
	return fallback
}
