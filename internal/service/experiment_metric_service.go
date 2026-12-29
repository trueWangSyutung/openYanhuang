package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/config"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/repository"
	"gorm.io/gorm"
)

// ExperimentMetricService 实验指标上报、统计显著性与胜出推荐服务接口
type ExperimentMetricService interface {
	Report(input ExperimentMetricInput) (*model.ExperimentMetricReport, error)
	BatchReport(inputs []ExperimentMetricInput) (*ExperimentMetricReportResult, error)
	Dashboard(experimentID uuid.UUID, startTime *time.Time, endTime *time.Time, confidence float64) (*ExperimentMetricDashboard, error)
	StartMaintenance(ctx context.Context) error
}

type ExperimentMetricInput struct {
	ProjectID    uuid.UUID
	ExperimentID uuid.UUID
	VariantID    uuid.UUID
	MetricName   string
	Value        float64
	Count        int64
	DeviceID     string
	ReportID     string
	ReportedAt   time.Time
	Metadata     map[string]interface{}
}

type ExperimentMetricReportResult struct {
	Accepted int `json:"accepted"`
	Failed   int `json:"failed"`
}

type ExperimentVariantStats struct {
	VariantID          uuid.UUID `json:"variant_id"`
	VariantName        string    `json:"variant_name"`
	IsControl          bool      `json:"is_control"`
	MetricName         string    `json:"metric_name"`
	Count              int64     `json:"count"`
	Mean               float64   `json:"mean"`
	StdDev             float64   `json:"std_dev"`
	Lift               float64   `json:"lift"`
	PValue             float64   `json:"p_value"`
	AdjustedPValue     float64   `json:"adjusted_p_value"`
	Significant        bool      `json:"significant"`
	CILower            float64   `json:"ci_lower"`
	CIUpper            float64   `json:"ci_upper"`
	BayesianWinProb    float64   `json:"bayesian_win_probability"`
	SuccessProbability bool      `json:"success_probability_available"`
}

type ExperimentMetricResult struct {
	MetricName     string                   `json:"metric_name"`
	Primary        bool                     `json:"primary"`
	BetterIs       string                   `json:"better_direction"`
	ControlMean    float64                  `json:"control_mean"`
	Variants       []ExperimentVariantStats `json:"variants"`
	RecommendedID  *uuid.UUID               `json:"recommended_variant_id,omitempty"`
	Recommendation string                   `json:"recommendation"`
}

type ExperimentMetricDashboard struct {
	ExperimentID uuid.UUID                `json:"experiment_id"`
	StartTime    time.Time                `json:"start_time"`
	EndTime      time.Time                `json:"end_time"`
	Metrics      []ExperimentMetricResult `json:"metrics"`
}

type experimentMetricService struct {
	repo *repository.Repository
	cfg  *config.Config
}

func NewExperimentMetricService(repo *repository.Repository, cfg *config.Config) ExperimentMetricService {
	return &experimentMetricService{repo: repo, cfg: cfg}
}

func (s *experimentMetricService) Report(input ExperimentMetricInput) (*model.ExperimentMetricReport, error) {
	result, err := s.BatchReport([]ExperimentMetricInput{input})
	if err != nil {
		return nil, err
	}
	if result.Accepted == 0 {
		return nil, fmt.Errorf("%w: metric report was rejected as duplicate or invalid", ErrInvalidParam)
	}
	return &model.ExperimentMetricReport{
		ProjectID:    input.ProjectID,
		ExperimentID: input.ExperimentID,
		VariantID:    input.VariantID,
		MetricName:   input.MetricName,
		Value:        input.Value,
		Count:        input.Count,
		DeviceID:     input.DeviceID,
		ReportID:     input.ReportID,
		ReportedAt:   input.ReportedAt,
	}, nil
}

func (s *experimentMetricService) BatchReport(inputs []ExperimentMetricInput) (*ExperimentMetricReportResult, error) {
	if len(inputs) == 0 {
		return nil, fmt.Errorf("%w: metrics is required", ErrInvalidParam)
	}
	if len(inputs) > s.cfg.Telemetry.MaxEventsPerBatch {
		return nil, ErrTooManyEvents
	}
	now := time.Now().UTC()
	reports := make([]model.ExperimentMetricReport, 0, len(inputs))
	for _, input := range inputs {
		report, err := s.buildReport(input, now)
		if err != nil {
			return nil, err
		}
		reports = append(reports, *report)
	}
	inserted, err := s.repo.ExperimentMetric.CreateReports(reports)
	if err != nil {
		return nil, err
	}
	return &ExperimentMetricReportResult{Accepted: int(inserted), Failed: len(reports) - int(inserted)}, nil
}

func (s *experimentMetricService) buildReport(input ExperimentMetricInput, now time.Time) (*model.ExperimentMetricReport, error) {
	experiment, err := s.repo.Experiment.GetByID(input.ExperimentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if experiment.ProjectID != input.ProjectID {
		return nil, fmt.Errorf("%w: experiment does not belong to project", ErrInvalidParam)
	}
	if !isExperimentActive(experiment.Status) {
		return nil, fmt.Errorf("%w: experiment is not accepting metrics", ErrInvalidStatus)
	}
	variantFound := false
	for _, variant := range experiment.Variants {
		if variant.ID == input.VariantID {
			variantFound = true
			break
		}
	}
	if !variantFound {
		return nil, fmt.Errorf("%w: variant does not belong to experiment", ErrInvalidParam)
	}
	if input.MetricName == "" || len(input.MetricName) > 64 || !deviceEventNamePattern.MatchString(input.MetricName) {
		return nil, fmt.Errorf("%w: metric_name is invalid", ErrInvalidParam)
	}
	reportedAt := input.ReportedAt
	if reportedAt.IsZero() {
		reportedAt = now
	}
	reportedAt = reportedAt.UTC()
	if reportedAt.Before(now.AddDate(0, 0, -s.cfg.Telemetry.EventRetentionDays)) || reportedAt.After(now.Add(time.Hour)) {
		return nil, fmt.Errorf("%w: reported_at is outside the accepted collection window", ErrInvalidParam)
	}
	count := input.Count
	if count <= 0 {
		count = 1
	}
	reportID := input.ReportID
	if reportID == "" {
		reportID = uuid.NewString()
	}
	return &model.ExperimentMetricReport{
		ID:           uuid.New(),
		ReportID:     reportID,
		ProjectID:    input.ProjectID,
		ExperimentID: experiment.ID,
		VariantID:    input.VariantID,
		MetricName:   input.MetricName,
		Value:        input.Value,
		Count:        count,
		DeviceID:     input.DeviceID,
		ReportedAt:   reportedAt,
		IngestedAt:   now,
		Metadata:     model.JSON(input.Metadata),
	}, nil
}

func (s *experimentMetricService) Dashboard(experimentID uuid.UUID, startTime *time.Time, endTime *time.Time, confidence float64) (*ExperimentMetricDashboard, error) {
	experiment, err := s.repo.Experiment.GetByID(experimentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	end := time.Now().UTC()
	start := end.Add(-7 * 24 * time.Hour)
	if startTime != nil {
		start = startTime.UTC()
	}
	if endTime != nil {
		end = endTime.UTC()
	}
	if !start.Before(end) {
		return nil, fmt.Errorf("%w: start_time must be before end_time", ErrInvalidParam)
	}
	if confidence <= 0 || confidence >= 1 {
		confidence = 0.95
	}
	rows, err := s.repo.ExperimentMetric.Aggregate(repository.ExperimentMetricQuery{
		ProjectID:    experiment.ProjectID,
		ExperimentID: experiment.ID,
		StartTime:    start,
		EndTime:      end,
	})
	if err != nil {
		return nil, err
	}
	byMetric := make(map[string][]repository.ExperimentMetricAggregate)
	for _, row := range rows {
		byMetric[row.MetricName] = append(byMetric[row.MetricName], row)
	}
	primaryMetrics := make(map[string]bool, len(experiment.Metrics))
	directions := make(map[string]string, len(experiment.Metrics))
	for _, metric := range experiment.Metrics {
		primaryMetrics[metric.Name] = metric.IsPrimary
		directions[metric.Name] = metric.Unit
	}
	results := make([]ExperimentMetricResult, 0, len(byMetric))
	for _, metric := range experiment.Metrics {
		results = append(results, s.buildMetricResult(experiment, metric.Name, primaryMetrics[metric.Name], directions[metric.Name], byMetric[metric.Name], confidence))
	}
	for name, aggregates := range byMetric {
		if _, defined := primaryMetrics[name]; !defined {
			results = append(results, s.buildMetricResult(experiment, name, false, "", aggregates, confidence))
		}
	}
	return &ExperimentMetricDashboard{
		ExperimentID: experiment.ID,
		StartTime:    start,
		EndTime:      end,
		Metrics:      results,
	}, nil
}

func (s *experimentMetricService) buildMetricResult(
	experiment *model.Experiment,
	metricName string,
	primary bool,
	direction string,
	rows []repository.ExperimentMetricAggregate,
	confidence float64,
) ExperimentMetricResult {
	stats := make([]ExperimentVariantStats, 0, len(rows))
	aggregates := make(map[uuid.UUID]repository.ExperimentMetricAggregate, len(rows))
	controlKey := uuid.Nil
	for _, row := range rows {
		aggregates[row.VariantID] = row
		var variant model.Variant
		for _, candidate := range experiment.Variants {
			if candidate.ID == row.VariantID {
				variant = candidate
				break
			}
		}
		statsRow := newExperimentStatsRow(row.Count, row.Mean, row.Sum, row.Squares, row.Min, row.Max)
		stat := ExperimentVariantStats{
			VariantID:   row.VariantID,
			VariantName: variant.Name,
			IsControl:   variant.IsControl,
			MetricName:  metricName,
			Count:       row.Count,
			Mean:        statsRow.mean,
			StdDev:      math.Sqrt(statsRow.variance()),
		}
		if variant.IsControl {
			controlKey = row.VariantID
			stat.Lift = 0
			stat.AdjustedPValue = 1
		}
		stats = append(stats, stat)
	}
	result := ExperimentMetricResult{
		MetricName: metricName,
		Primary:    primary,
		BetterIs:   betterDirection(direction),
		Variants:   stats,
	}
	controlAggregate, hasControl := aggregates[controlKey]
	if !hasControl {
		result.Recommendation = "no control variant data"
		return result
	}
	result.ControlMean = controlAggregate.Mean
	controlStats := newExperimentStatsRow(controlAggregate.Count, controlAggregate.Mean, controlAggregate.Sum, controlAggregate.Squares, controlAggregate.Min, controlAggregate.Max)
	pValues := make([]float64, 0, len(result.Variants))
	indices := make([]int, 0, len(result.Variants))
	for i := range result.Variants {
		if result.Variants[i].IsControl {
			continue
		}
		variantAggregate := aggregates[result.Variants[i].VariantID]
		variantStats := newExperimentStatsRow(variantAggregate.Count, variantAggregate.Mean, variantAggregate.Sum, variantAggregate.Squares, variantAggregate.Min, variantAggregate.Max)
		if math.Abs(controlStats.mean) > 0 {
			result.Variants[i].Lift = roundFloat((variantStats.mean - controlStats.mean) / math.Abs(controlStats.mean) * 100)
		}
		diff := variantStats.mean - controlStats.mean
		se := math.Sqrt(controlStats.variance()/float64(controlStats.count) +
			variantStats.variance()/float64(variantStats.count))
		if se > 0 {
			z := normalQuantile(0.5 + confidence/2)
			result.Variants[i].CILower = roundFloat(diff - z*se)
			result.Variants[i].CIUpper = roundFloat(diff + z*se)
		}
		p := welchStatsP(controlStats, variantStats)
		result.Variants[i].PValue = p
		pValues = append(pValues, p)
		indices = append(indices, i)

		bayesian, ok := betaWinProbability(controlStats, variantStats)
		result.Variants[i].SuccessProbability = ok
		if ok {
			result.Variants[i].BayesianWinProb = bayesian
		} else if se > 0 {
			result.Variants[i].BayesianWinProb = roundFloat(normalCDF(diff / se))
		}
	}
	adjusted := benjaminiHochberg(pValues)
	for i, originalIndex := range indices {
		result.Variants[originalIndex].AdjustedPValue = adjusted[i]
		result.Variants[originalIndex].Significant = adjusted[i] < (1 - confidence)
	}
	result.RecommendedID, result.Recommendation = recommendVariant(result.Variants, result.BetterIs, 1-confidence)
	return result
}

func betterDirection(direction string) string {
	switch direction {
	case "decrease", "lower":
		return "lower"
	default:
		return "higher"
	}
}

func recommendVariant(stats []ExperimentVariantStats, direction string, alpha float64) (*uuid.UUID, string) {
	var best *ExperimentVariantStats
	bestValue := 0.0
	for i := range stats {
		if stats[i].IsControl || !stats[i].Significant || stats[i].AdjustedPValue >= alpha {
			continue
		}
		value := stats[i].Mean
		if direction == "lower" {
			value = -value
		}
		if best == nil || value > bestValue {
			candidate := stats[i]
			best = &candidate
			bestValue = value
		}
	}
	if best == nil {
		return nil, "样本不足或结果不显著，暂不推荐胜出变体"
	}
	return &best.VariantID, fmt.Sprintf("推荐变体 %s，多重比较校正后 p=%.4f，贝叶斯胜出概率=%.2f%%", best.VariantName, best.AdjustedPValue, best.BayesianWinProb*100)
}

func welchP(control repository.ExperimentMetricAggregate, variant repository.ExperimentMetricAggregate) float64 {
	return welchStatsP(
		newExperimentStatsRow(control.Count, control.Mean, control.Sum, control.Squares, control.Min, control.Max),
		newExperimentStatsRow(variant.Count, variant.Mean, variant.Sum, variant.Squares, variant.Min, variant.Max),
	)
}

func welchStatsP(control, variant experimentStatsRow) float64 {
	if control.count < 2 || variant.count < 2 {
		return 1
	}
	denominator := control.variance()/float64(control.count) + variant.variance()/float64(variant.count)
	if denominator <= 0 {
		return 1
	}
	z := math.Abs(variant.mean-control.mean) / math.Sqrt(denominator)
	return roundFloat(math.Erfc(z / math.Sqrt2))
}

func isExperimentActive(status string) bool {
	return status == "running" || status == "paused"
}

func (s *experimentMetricService) StartMaintenance(ctx context.Context) error {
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

func (s *experimentMetricService) runMaintenance(ctx context.Context) {
	now := time.Now().UTC()
	for offset := 0; offset <= 1; offset++ {
		select {
		case <-ctx.Done():
			return
		default:
		}
		if err := s.repo.ExperimentMetric.EnsurePartition(now.AddDate(0, 0, offset)); err != nil {
			slog.Warn("experiment_metric_partition_create_failed", "error", err)
		}
	}
	before := now.AddDate(0, 0, -s.cfg.Telemetry.EventRetentionDays)
	if _, err := s.repo.ExperimentMetric.DropExpiredPartitions(before); err != nil {
		slog.Warn("experiment_metric_partition_cleanup_failed", "error", err)
	}
}
