package service

import (
	"math"
	"testing"
)

func TestBenjaminiHochbergAdjustsAndPreservesOrder(t *testing.T) {
	adjusted := benjaminiHochberg([]float64{0.001, 0.01, 0.04})
	if math.Abs(adjusted[0]-0.003) > 0.0001 {
		t.Fatalf("expected first adjusted p near 0.003, got %v", adjusted)
	}
	if adjusted[1] < adjusted[0] || adjusted[2] < adjusted[1] {
		t.Fatalf("expected monotonic adjusted p-values, got %v", adjusted)
	}
}

func TestBetaWinProbabilityFavorsHigherConversion(t *testing.T) {
	control := newExperimentStatsRow(1000, 0.1, 100, 100, 0, 1)
	variant := newExperimentStatsRow(1000, 0.2, 200, 200, 0, 1)
	probability, ok := betaWinProbability(control, variant)
	if !ok {
		t.Fatal("expected binary aggregate support")
	}
	if probability <= 0.99 {
		t.Fatalf("expected high win probability, got %.4f", probability)
	}
}
