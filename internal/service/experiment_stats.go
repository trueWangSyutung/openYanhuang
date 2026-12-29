package service

import "math"

func normalCDF(x float64) float64 {
	return 0.5 * math.Erfc(-x/math.Sqrt2)
}

func normalQuantile(p float64) float64 {
	if p <= 0 {
		return -math.MaxFloat32
	}
	if p >= 1 {
		return math.MaxFloat32
	}
	low, high := -8.0, 8.0
	for i := 0; i < 80; i++ {
		mid := (low + high) / 2
		if normalCDF(mid) < p {
			low = mid
		} else {
			high = mid
		}
	}
	return (low + high) / 2
}

// benjaminiHochberg returns adjusted p-values in the original order.
func benjaminiHochberg(pValues []float64) []float64 {
	adjusted := make([]float64, len(pValues))
	if len(pValues) == 0 {
		return adjusted
	}
	type ranked struct {
		value float64
		index int
	}
	values := make([]ranked, 0, len(pValues))
	for i, p := range pValues {
		if math.IsNaN(p) {
			p = 1
		}
		if p < 0 {
			p = 0
		}
		if p > 1 {
			p = 1
		}
		values = append(values, ranked{value: p, index: i})
	}
	for i := 0; i < len(values); i++ {
		for j := i + 1; j < len(values); j++ {
			if values[j].value < values[i].value {
				values[i], values[j] = values[j], values[i]
			}
		}
	}
	total := float64(len(values))
	previous := 1.0
	for i := len(values) - 1; i >= 0; i-- {
		rank := float64(i + 1)
		candidate := values[i].value * total / rank
		if candidate > previous {
			candidate = previous
		}
		if candidate > 1 {
			candidate = 1
		}
		adjusted[values[i].index] = candidate
		previous = candidate
	}
	return adjusted
}

func betaLogPDF(x, alpha, beta float64) float64 {
	if x <= 0 || x >= 1 {
		return -math.MaxFloat32
	}
	lgammaSum, _ := math.Lgamma(alpha + beta)
	lgammaAlpha, _ := math.Lgamma(alpha)
	lgammaBeta, _ := math.Lgamma(beta)
	normalizer := lgammaSum - lgammaAlpha - lgammaBeta
	return normalizer + (alpha-1)*math.Log(x) + (beta-1)*math.Log1p(-x)
}

func betaPosterior(row experimentStatsRow) (float64, float64, bool) {
	if !row.binary {
		return 0, 0, false
	}
	successes := row.sum
	if successes < 0 {
		successes = 0
	}
	if successes > float64(row.count) {
		successes = float64(row.count)
	}
	return successes + 1, float64(row.count) - successes + 1, true
}

func betaWinProbability(control, variant experimentStatsRow) (float64, bool) {
	controlAlpha, controlBeta, controlBinary := betaPosterior(control)
	variantAlpha, variantBeta, variantBinary := betaPosterior(variant)
	if !controlBinary || !variantBinary {
		return 0, false
	}
	const grid = 1024
	step := 1.0 / (grid + 1)
	controlCDF := make([]float64, grid)
	area := 0.0
	for i := 0; i < grid; i++ {
		x := (float64(i) + 0.5) * step
		density := math.Exp(betaLogPDF(x, controlAlpha, controlBeta))
		area += density * step
		controlCDF[i] = area
	}
	if area <= 0 {
		return 0, true
	}
	for i := range controlCDF {
		controlCDF[i] /= area
	}
	probability := 0.0
	for i := 0; i < grid; i++ {
		x := (float64(i) + 0.5) * step
		density := math.Exp(betaLogPDF(x, variantAlpha, variantBeta))
		probability += density * step * controlCDF[i]
	}
	if math.IsNaN(probability) {
		return 0, true
	}
	if probability < 0 {
		return 0, true
	}
	if probability > 1 {
		return 1, true
	}
	return probability, true
}

func isBinaryAggregate(row experimentStatsRow) bool {
	if row.count <= 0 {
		return false
	}
	if row.min < -0.000001 || row.max > 1.000001 {
		return false
	}
	tolerance := math.Max(0.0001, float64(row.count)*0.0001)
	return math.Abs(row.squares-row.sum) <= tolerance
}

type experimentStatsRow struct {
	count   int64
	mean    float64
	sum     float64
	squares float64
	min     float64
	max     float64
	binary  bool
}

func newExperimentStatsRow(count int64, mean, sum, squares, min, max float64) experimentStatsRow {
	row := experimentStatsRow{
		count:   count,
		mean:    mean,
		sum:     sum,
		squares: squares,
		min:     min,
		max:     max,
	}
	row.binary = isBinaryAggregate(row)
	return row
}

func (r experimentStatsRow) variance() float64 {
	if r.count < 2 {
		return 0
	}
	variance := (r.squares - r.mean*r.mean*float64(r.count)) / float64(r.count-1)
	if variance < 0 {
		return 0
	}
	return variance
}
