package service

import (
	"math"
	"testing"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/repository"
)

func TestWelchPDetectsLargeDifference(t *testing.T) {
	control := repository.ExperimentMetricAggregate{
		Count:   1000,
		Mean:    0.1,
		Squares: float64(1000 * 0.1),
	}
	variant := repository.ExperimentMetricAggregate{
		Count:   1000,
		Mean:    0.2,
		Squares: float64(1000 * 0.2),
	}
	p := welchP(control, variant)
	if p >= 0.05 {
		t.Fatalf("expected significant result, got p=%f", p)
	}
}

func TestRecommendVariantIgnoresInsignificant(t *testing.T) {
	control := uuid.New()
	winner := uuid.New()
	stats := []ExperimentVariantStats{
		{VariantID: control, VariantName: "A", IsControl: true, Mean: 1},
		{VariantID: winner, VariantName: "B", Mean: 2, AdjustedPValue: 0.2, Significant: false},
	}
	id, reason := recommendVariant(stats, "higher", 0.05)
	if id != nil {
		t.Fatalf("expected no recommendation, got %s", reason)
	}
}

func TestRecommendVariantSelectsBestSignificant(t *testing.T) {
	control := uuid.New()
	loser := uuid.New()
	winner := uuid.New()
	stats := []ExperimentVariantStats{
		{VariantID: control, VariantName: "A", IsControl: true, Mean: 1},
		{VariantID: loser, VariantName: "B", Mean: 1.2, AdjustedPValue: 0.01, Significant: true},
		{VariantID: winner, VariantName: "C", Mean: 1.5, AdjustedPValue: 0.001, Significant: true},
	}
	id, reason := recommendVariant(stats, "higher", 0.05)
	if id == nil || *id != winner {
		t.Fatalf("expected winner C, got %v (%s)", id, reason)
	}
}

func TestSampleVarianceNeverNegative(t *testing.T) {
	row := newExperimentStatsRow(2, 1, 2, 2, 1, 1)
	if math.Signbit(row.variance()) {
		t.Fatal("expected non-negative variance")
	}
}
