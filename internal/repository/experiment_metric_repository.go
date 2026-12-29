package repository

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"gorm.io/gorm"
)

// ExperimentMetricQuery 实验指标查询条件
type ExperimentMetricQuery struct {
	ProjectID    uuid.UUID
	ExperimentID uuid.UUID
	VariantID    *uuid.UUID
	MetricName   string
	StartTime    time.Time
	EndTime      time.Time
}

// ExperimentMetricAggregate 单变体指标聚合
type ExperimentMetricAggregate struct {
	VariantID  uuid.UUID `gorm:"column:variant_id"`
	MetricName string    `gorm:"column:metric_name"`
	Count      int64     `gorm:"column:sample_count"`
	Sum        float64   `gorm:"column:value_sum"`
	Squares    float64   `gorm:"column:value_squares"`
	Mean       float64   `gorm:"column:value_mean"`
	Min        float64   `gorm:"column:value_min"`
	Max        float64   `gorm:"column:value_max"`
}

// ExperimentMetricRepository 实验指标仓储接口
type ExperimentMetricRepository interface {
	EnsurePartition(day time.Time) error
	CreateReports(reports []model.ExperimentMetricReport) (int64, error)
	Aggregate(query ExperimentMetricQuery) ([]ExperimentMetricAggregate, error)
	DropExpiredPartitions(before time.Time) (int, error)
}

type experimentMetricRepository struct {
	db          *gorm.DB
	partitionMu sync.Mutex
	partitions  map[string]bool
}

func NewExperimentMetricRepository(db *gorm.DB) ExperimentMetricRepository {
	return &experimentMetricRepository{db: db, partitions: make(map[string]bool)}
}

func (r *experimentMetricRepository) EnsurePartition(day time.Time) error {
	name := experimentMetricPartitionName(day)
	r.partitionMu.Lock()
	if r.partitions[name] {
		r.partitionMu.Unlock()
		return nil
	}
	r.partitionMu.Unlock()
	from := startOfDay(day)
	to := from.AddDate(0, 0, 1)
	sql := fmt.Sprintf(
		`CREATE TABLE IF NOT EXISTS %s PARTITION OF experiment_metric_reports FOR VALUES FROM ('%s') TO ('%s')`,
		name, from.UTC().Format(time.RFC3339), to.UTC().Format(time.RFC3339),
	)
	if err := r.db.Exec(sql).Error; err != nil {
		return err
	}
	r.partitionMu.Lock()
	r.partitions[name] = true
	r.partitionMu.Unlock()
	return nil
}

func (r *experimentMetricRepository) CreateReports(reports []model.ExperimentMetricReport) (int64, error) {
	if len(reports) == 0 {
		return 0, nil
	}
	byDate := make(map[time.Time][]model.ExperimentMetricReport)
	for _, report := range reports {
		day := startOfDay(report.ReportedAt)
		byDate[day] = append(byDate[day], report)
	}
	dates := make([]time.Time, 0, len(byDate))
	for day := range byDate {
		dates = append(dates, day)
	}
	sort.Slice(dates, func(i, j int) bool { return dates[i].Before(dates[j]) })

	var inserted int64
	for _, day := range dates {
		if err := r.EnsurePartition(day); err != nil {
			return inserted, err
		}
		count, err := r.insertForDate(byDate[day])
		inserted += count
		if err != nil {
			return inserted, err
		}
	}
	return inserted, nil
}

func (r *experimentMetricRepository) insertForDate(reports []model.ExperimentMetricReport) (int64, error) {
	placeholders := make([]string, 0, len(reports))
	args := make([]interface{}, 0, len(reports)*11)
	parameter := 1
	for _, report := range reports {
		metadata, err := marshalJSON(report.Metadata)
		if err != nil {
			return 0, err
		}
		placeholders = append(placeholders, fmt.Sprintf(
			"($%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d)",
			parameter, parameter+1, parameter+2, parameter+3, parameter+4,
			parameter+5, parameter+6, parameter+7, parameter+8, parameter+9, parameter+10,
		))
		args = append(args, report.ID, report.ReportID, report.ProjectID, report.ExperimentID, report.VariantID,
			report.MetricName, report.Value, report.Count, report.DeviceID, report.ReportedAt, metadata)
		parameter += 11
	}
	query := fmt.Sprintf(
		`INSERT INTO experiment_metric_reports
			(id, report_id, project_id, experiment_id, variant_id, metric_name, value, count, device_id, reported_at, metadata)
		 VALUES %s ON CONFLICT (report_id, reported_at) DO NOTHING`,
		strings.Join(placeholders, ","),
	)
	result := r.db.Exec(query, args...)
	return result.RowsAffected, result.Error
}

func (r *experimentMetricRepository) Aggregate(query ExperimentMetricQuery) ([]ExperimentMetricAggregate, error) {
	tx := r.db.Model(&model.ExperimentMetricReport{}).
		Select(`variant_id, metric_name, SUM(count)::bigint AS sample_count,
			SUM(value * count) AS value_sum,
			SUM((value * value) * count) AS value_squares,
			SUM(value * count) / NULLIF(SUM(count), 0) AS value_mean,
			MIN(value) AS value_min,
			MAX(value) AS value_max`).
		Where("project_id = ? AND experiment_id = ? AND reported_at >= ? AND reported_at < ?",
			query.ProjectID, query.ExperimentID, query.StartTime, query.EndTime)
	if query.VariantID != nil {
		tx = tx.Where("variant_id = ?", *query.VariantID)
	}
	if query.MetricName != "" {
		tx = tx.Where("metric_name = ?", query.MetricName)
	}
	var rows []ExperimentMetricAggregate
	err := tx.Group("variant_id, metric_name").Scan(&rows).Error
	return rows, err
}

func (r *experimentMetricRepository) DropExpiredPartitions(before time.Time) (int, error) {
	rows, err := r.db.Raw(`
		SELECT c.relname
		FROM pg_inherits i
		JOIN pg_class c ON c.oid = i.inhrelid
		JOIN pg_class p ON p.oid = i.inhparent
		WHERE p.relname = 'experiment_metric_reports'
	`).Rows()
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	dropped := 0
	pattern := regexp.MustCompile(`^experiment_metric_reports_[0-9]{8}$`)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return dropped, err
		}
		if !pattern.MatchString(name) {
			continue
		}
		day, err := time.Parse("20060102", name[len("experiment_metric_reports_"):])
		if err != nil || !day.Before(before) {
			continue
		}
		if err := r.db.Exec("DROP TABLE IF EXISTS " + name).Error; err != nil {
			return dropped, err
		}
		r.partitionMu.Lock()
		delete(r.partitions, name)
		r.partitionMu.Unlock()
		dropped++
	}
	return dropped, rows.Err()
}

func experimentMetricPartitionName(day time.Time) string {
	return "experiment_metric_reports_" + day.UTC().Format("20060102")
}
