package service

import (
	"context"
	"log/slog"
	"time"
)

func (s *deviceService) StartMaintenance(ctx context.Context) error {
	go func() {
		s.runMaintenance(ctx)
		ticker := time.NewTicker(6 * time.Hour)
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

func (s *deviceService) runMaintenance(ctx context.Context) {
	now := time.Now().UTC()
	for offset := 0; offset <= 1; offset++ {
		if ctx.Err() != nil {
			return
		}
		if err := s.repo.Device.EnsurePartition(now.AddDate(0, 0, offset)); err != nil {
			slog.Warn("device_event_partition_create_failed", "error", err)
		}
	}
	before := now.AddDate(0, 0, -s.cfg.Telemetry.EventRetentionDays)
	if _, err := s.repo.Device.DropExpiredPartitions(before); err != nil {
		slog.Warn("device_event_partition_cleanup_failed", "error", err)
	}
}
