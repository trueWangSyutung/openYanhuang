package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"gorm.io/gorm"
)

var resetDeviceIDPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)

type DevicePrivacyResult struct {
	DeviceID       string    `json:"device_id"`
	PreviousIDHash string    `json:"previous_id_hash"`
	Anonymized     bool      `json:"anonymized"`
	MaintainedAt   time.Time `json:"maintained_at"`
}

func (s *deviceService) ResetDeviceIdentifier(ctx context.Context, id uuid.UUID, requested string) (*DevicePrivacyResult, error) {
	device, err := s.repo.Device.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	newID := uuid.NewString()
	if requested != "" {
		if !resetDeviceIDPattern.MatchString(requested) {
			return nil, fmt.Errorf("%w: invalid device identifier", ErrInvalidParam)
		}
		newID = requested
	}
	existing, lookupErr := s.repo.Device.GetByExternalID(device.ProjectID, device.Environment, newID)
	if lookupErr == nil && existing.ID != device.ID {
		return nil, fmt.Errorf("%w: device identifier already exists", ErrConflict)
	}
	if lookupErr != nil && !errors.Is(lookupErr, gorm.ErrRecordNotFound) {
		return nil, lookupErr
	}
	previousID := device.DeviceID
	if err := s.repo.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return tx.Model(&model.Device{}).Where("id = ?", device.ID).
			Update("device_id", newID).Error
	}); err != nil {
		return nil, err
	}
	return &DevicePrivacyResult{
		DeviceID: newID, PreviousIDHash: hashIdentifier(previousID),
		MaintainedAt: time.Now().UTC(),
	}, nil
}

func (s *deviceService) AnonymizeDevice(ctx context.Context, id uuid.UUID) (*DevicePrivacyResult, error) {
	device, err := s.repo.Device.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	anonymousID := "anonymized-" + uuid.NewString()
	previousID := device.DeviceID
	if err := s.repo.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`
UPDATE device_events
SET device_id = ?, payload = jsonb_set(payload, '{properties}', COALESCE(payload -> 'properties', '{}'::jsonb) - 'user_id' - 'account_id' - 'email' - 'phone')
WHERE project_id = ? AND environment = ? AND device_id = ?`,
			anonymousID, device.ProjectID, device.Environment, previousID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
UPDATE experiment_metric_reports
SET device_id = ?, metadata = COALESCE(metadata, '{}'::jsonb) - 'user_id' - 'account_id' - 'email' - 'phone'
WHERE project_id = ? AND device_id = ?`, anonymousID, device.ProjectID, previousID).Error; err != nil {
			return err
		}
		return tx.Model(&model.Device{}).Where("id = ?", device.ID).Updates(map[string]any{
			"device_id": anonymousID, "manufacturer": "", "brand": "", "model": "", "os": "",
			"os_version": "", "rom_version": "", "app_version": "", "status": "disabled",
			"consent_granted": false, "last_seen_at": nil,
		}).Error
	}); err != nil {
		return nil, err
	}
	return &DevicePrivacyResult{
		DeviceID: anonymousID, PreviousIDHash: hashIdentifier(previousID),
		Anonymized: true, MaintainedAt: time.Now().UTC(),
	}, nil
}

func hashIdentifier(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
