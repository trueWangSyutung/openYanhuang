package service

import (
	"hash/crc32"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
)

func (s *configService) getExperimentInfo(groupID uuid.UUID, environment string, deviceInfo *DeviceInfo) (*ExperimentInfo, model.JSON, error) {
	experiments, err := s.listGroupExperiments(groupID, environment)
	if err != nil {
		return nil, nil, err
	}

	now := time.Now()
	for _, experiment := range experiments {
		if !experimentAcceptsTraffic(experiment, now) {
			continue
		}
		if len(experiment.Targeting) > 0 && !s.matchExperimentTargeting(experiment.Targeting, deviceInfo) {
			continue
		}
		variantID := s.calculateVariant(experiment.HashSalt, deviceInfo.DeviceID, experiment.Variants)
		if variantID == "" {
			continue
		}
		return &ExperimentInfo{ID: experiment.ID.String(), VariantID: variantID}, variantConfigValues(experiment.Variants, variantID), nil
	}
	return nil, nil, nil
}

func experimentAcceptsTraffic(experiment model.Experiment, now time.Time) bool {
	if experiment.Status != "running" {
		return false
	}
	if experiment.StartTime != nil && now.Before(*experiment.StartTime) {
		return false
	}
	return experiment.EndTime == nil || !now.After(*experiment.EndTime)
}

func variantConfigValues(variants []model.Variant, variantID string) model.JSON {
	for _, variant := range variants {
		if variant.ID.String() == variantID {
			return variant.ConfigValues
		}
	}
	return nil
}

func (s *configService) matchExperimentTargeting(targeting []model.ExperimentTargeting, deviceInfo *DeviceInfo) bool {
	for _, item := range targeting {
		condition := model.StrategyCondition{
			Dimension: item.Dimension,
			Operator:  item.Operator,
			Values:    item.Values,
		}
		if !s.matchCondition(condition, deviceInfo) {
			return false
		}
	}
	return true
}

func (s *configService) calculateVariant(hashSalt string, deviceID string, variants []model.Variant) string {
	bucket := int(crc32.ChecksumIEEE([]byte(hashSalt+deviceID)) % 100)
	cumulative := 0
	for _, variant := range variants {
		cumulative += variant.TrafficWeight
		if bucket < cumulative {
			return variant.ID.String()
		}
	}
	return ""
}
