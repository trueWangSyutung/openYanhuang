package service

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// FunnelRequest calculates ordered device conversion through event steps.
type FunnelRequest struct {
	ProjectID   uuid.UUID    `json:"project_id"`
	Environment string       `json:"environment"`
	Steps       []FunnelStep `json:"steps"`
	StartTime   time.Time    `json:"start_time"`
	EndTime     time.Time    `json:"end_time"`
	WindowHours int          `json:"window_hours"`
}

type FunnelStep struct {
	EventName     string `json:"event_name"`
	PropertyKey   string `json:"property_key,omitempty"`
	PropertyValue string `json:"property_value,omitempty"`
}

type FunnelStepResult struct {
	Name       string  `json:"name"`
	Devices    int64   `json:"devices"`
	Conversion float64 `json:"conversion"`
	Dropoff    int64   `json:"dropoff"`
}

type FunnelResult struct {
	StartTime time.Time          `json:"start_time"`
	EndTime   time.Time          `json:"end_time"`
	Steps     []FunnelStepResult `json:"steps"`
	Overall   float64            `json:"overall_conversion"`
}

type RetentionRequest struct {
	ProjectID   uuid.UUID `json:"project_id"`
	Environment string    `json:"environment"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	Windows     []int     `json:"windows"`
}

type RetentionPoint struct {
	Day   int     `json:"day"`
	Users int64   `json:"users"`
	Rate  float64 `json:"rate"`
}

type RetentionCohort struct {
	CohortDate string           `json:"cohort_date"`
	Users      int64            `json:"users"`
	Points     []RetentionPoint `json:"points"`
}

type RetentionResult struct {
	Cohorts []RetentionCohort `json:"cohorts"`
}

type EventPropertyRequest struct {
	ProjectID   uuid.UUID `json:"project_id"`
	Environment string    `json:"environment"`
	EventName   string    `json:"event_name"`
	PropertyKey string    `json:"property_key"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	Limit       int       `json:"limit"`
}

type EventPropertyValue struct {
	Value      string  `json:"value"`
	Events     int64   `json:"events"`
	Devices    int64   `json:"devices"`
	Percentage float64 `json:"percentage"`
}

type EventPropertyResult struct {
	EventName   string               `json:"event_name"`
	PropertyKey string               `json:"property_key"`
	Values      []EventPropertyValue `json:"values"`
}

type ExportRequest struct {
	ProjectID   uuid.UUID         `json:"project_id"`
	Environment string            `json:"environment"`
	TableName   string            `json:"table_name"`
	Columns     []string          `json:"columns"`
	Filters     map[string]string `json:"filters"`
	StartTime   time.Time         `json:"start_time"`
	EndTime     time.Time         `json:"end_time"`
	Limit       int               `json:"limit"`
}

type ExportResult struct {
	Filename  string           `json:"filename"`
	Format    string           `json:"format"`
	Columns   []string         `json:"columns"`
	Rows      []map[string]any `json:"rows"`
	RowCount  int              `json:"row_count"`
	Truncated bool             `json:"truncated"`
}

func (s *analyticsService) Funnel(ctx context.Context, req FunnelRequest) (*FunnelResult, error) {
	db, err := s.dataDB()
	if err != nil {
		return nil, err
	}
	if req.ProjectID == uuid.Nil || len(req.Steps) == 0 || len(req.Steps) > 20 {
		return nil, fmt.Errorf("%w: project_id and 1 to 20 funnel steps are required", ErrInvalidParam)
	}
	if req.StartTime.IsZero() || req.EndTime.IsZero() || !req.StartTime.Before(req.EndTime) {
		return nil, fmt.Errorf("%w: a valid start_time and end_time are required", ErrInvalidParam)
	}
	if req.WindowHours <= 0 {
		req.WindowHours = 24
	}
	ctes, args := buildFunnelQueries(req)
	result := &FunnelResult{StartTime: req.StartTime.UTC(), EndTime: req.EndTime.UTC(), Steps: make([]FunnelStepResult, 0, len(req.Steps))}
	previous := int64(0)
	for index, step := range req.Steps {
		query := fmt.Sprintf("WITH %s\nSELECT COUNT(*)::bigint FROM funnel_%d", strings.Join(ctes, ",\n"), index)
		var count int64
		if err := db.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
			return nil, err
		}
		conversion := 100.0
		if index > 0 && previous > 0 {
			conversion = roundFloat(float64(count) / float64(previous) * 100)
		}
		result.Steps = append(result.Steps, FunnelStepResult{
			Name: step.EventName, Devices: count, Conversion: conversion, Dropoff: maxInt64(0, previous-count),
		})
		previous = count
	}
	if len(result.Steps) > 0 && result.Steps[0].Devices > 0 {
		result.Overall = roundFloat(float64(result.Steps[len(result.Steps)-1].Devices) / float64(result.Steps[0].Devices) * 100)
	}
	return result, nil
}

func buildFunnelQueries(req FunnelRequest) ([]string, []any) {
	args := []any{req.ProjectID, req.StartTime.UTC(), req.EndTime.UTC(), req.WindowHours}
	next := 1
	projectParam := next
	next++
	startParam := next
	next++
	endParam := next
	next++
	windowParam := next
	next++
	envParam := 0
	if req.Environment != "" {
		envParam = next
		args = append(args, req.Environment)
		next++
	}
	ctes := make([]string, 0, len(req.Steps))
	for index, step := range req.Steps {
		eventParam := next
		args = append(args, step.EventName)
		next++
		conditions := []string{
			fmt.Sprintf("project_id = $%d", projectParam),
			fmt.Sprintf("event_name = $%d", eventParam),
		}
		alias := ""
		if index > 0 {
			alias = "e."
			conditions[0] = fmt.Sprintf("%sproject_id = $%d", alias, projectParam)
			conditions[1] = fmt.Sprintf("%sevent_name = $%d", alias, eventParam)
		}

		if index == 0 {
			conditions = append(conditions,
				fmt.Sprintf("event_time >= $%d", startParam),
				fmt.Sprintf("event_time < $%d", endParam),
			)
		} else {
			conditions = append(conditions,
				fmt.Sprintf("%sevent_time >= p.first_time", alias),
				fmt.Sprintf("%sevent_time < p.first_time + make_interval(hours => $%d)", alias, windowParam),
			)
		}
		if req.Environment != "" {
			conditions = append(conditions, fmt.Sprintf("%senvironment = $%d", alias, envParam))
		}
		if step.PropertyKey != "" || step.PropertyValue != "" {
			keyParam := next
			valueParam := next + 1
			next += 2
			args = append(args, step.PropertyKey, step.PropertyValue)
			conditions = append(conditions, fmt.Sprintf("%spayload -> 'properties' ->> $%d = $%d", alias, keyParam, valueParam))
		}
		if index == 0 {
			ctes = append(ctes, fmt.Sprintf(`funnel_0 AS (
  SELECT device_id, MIN(event_time) AS first_time
  FROM device_events
  WHERE %s
  GROUP BY device_id
)`, strings.Join(conditions, "\n    AND ")))
			continue
		}
		ctes = append(ctes, fmt.Sprintf(`funnel_%d AS (
  SELECT p.device_id, MIN(e.event_time) AS first_time
  FROM funnel_%d p
  JOIN device_events e ON e.device_id = p.device_id
  WHERE %s
  GROUP BY p.device_id
)`, index, index-1, strings.Join(conditions, "\n    AND ")))
	}
	return ctes, args
}

func (s *analyticsService) Retention(ctx context.Context, req RetentionRequest) (*RetentionResult, error) {
	db, err := s.dataDB()
	if err != nil {
		return nil, err
	}
	if req.ProjectID == uuid.Nil || len(req.Windows) == 0 {
		return nil, fmt.Errorf("%w: project_id and retention windows are required", ErrInvalidParam)
	}
	if req.StartTime.IsZero() || req.EndTime.IsZero() || !req.StartTime.Before(req.EndTime) {
		return nil, fmt.Errorf("%w: a valid start_time and end_time are required", ErrInvalidParam)
	}
	args := []any{req.ProjectID, req.StartTime.UTC(), req.EndTime.UTC()}
	conditions := []string{"project_id = $1", "event_time >= $2", "event_time < $3"}
	if req.Environment != "" {
		conditions = append(conditions, "environment = $4")
		args = append(args, req.Environment)
	}
	query := fmt.Sprintf(`WITH first_events AS (
  SELECT device_id, MIN(DATE(event_time)) AS cohort_date
  FROM device_events
  WHERE %s
  GROUP BY device_id
), active AS (
  SELECT DISTINCT device_id, DATE(event_time) AS active_date
  FROM device_events
  WHERE %s
)
SELECT f.cohort_date, a.active_date, COUNT(DISTINCT f.device_id)::bigint
FROM first_events f
JOIN active a ON a.device_id = f.device_id
GROUP BY f.cohort_date, a.active_date
ORDER BY f.cohort_date, a.active_date`, strings.Join(conditions, " AND "), strings.Join(conditions, " AND "))
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type point struct {
		day   int
		users int64
	}
	data := make(map[string]map[int]int64)
	totals := make(map[string]int64)
	for rows.Next() {
		var cohort, active time.Time
		var users int64
		if err := rows.Scan(&cohort, &active, &users); err != nil {
			return nil, err
		}
		day := int(active.Sub(cohort).Hours() / 24)
		key := cohort.Format(time.DateOnly)
		if data[key] == nil {
			data[key] = map[int]int64{}
		}
		data[key][day] = users
		if day == 0 {
			totals[key] = users
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	result := &RetentionResult{Cohorts: make([]RetentionCohort, 0, len(totals))}
	cohortDates := make([]string, 0, len(totals))
	for date := range totals {
		cohortDates = append(cohortDates, date)
	}
	sortStrings(cohortDates)
	for _, date := range cohortDates {
		total := totals[date]
		points := make([]RetentionPoint, 0, len(req.Windows))
		for _, window := range req.Windows {
			users := data[date][window]
			rate := 0.0
			if total > 0 {
				rate = roundFloat(float64(users) / float64(total) * 100)
			}
			points = append(points, RetentionPoint{Day: window, Users: users, Rate: rate})
		}
		result.Cohorts = append(result.Cohorts, RetentionCohort{CohortDate: date, Users: total, Points: points})
	}
	return result, nil
}

func (s *analyticsService) EventProperties(ctx context.Context, req EventPropertyRequest) (*EventPropertyResult, error) {
	db, err := s.dataDB()
	if err != nil {
		return nil, err
	}
	if req.ProjectID == uuid.Nil || req.EventName == "" || req.PropertyKey == "" {
		return nil, fmt.Errorf("%w: project_id, event_name and property_key are required", ErrInvalidParam)
	}
	if req.Limit <= 0 || req.Limit > 200 {
		req.Limit = 20
	}
	args := []any{req.ProjectID, req.EventName, req.StartTime.UTC(), req.EndTime.UTC(), req.PropertyKey, req.Limit}
	conditions := []string{"project_id = $1", "event_name = $2", "event_time >= $3", "event_time < $4"}
	if req.Environment != "" {
		conditions = append(conditions, "environment = $7")
		args = append(args, req.Environment)
	}
	filter := strings.Join(conditions, " AND ")
	query := fmt.Sprintf(`WITH total AS (
  SELECT COUNT(*)::bigint AS events
  FROM device_events
  WHERE %s
)
SELECT COALESCE(payload -> 'properties' ->> $5, '__missing__') AS value,
       COUNT(*)::bigint AS events,
       COUNT(DISTINCT device_id)::bigint AS devices,
       MAX(total.events)::bigint AS total_events
FROM device_events
CROSS JOIN total
WHERE %s
GROUP BY 1
ORDER BY events DESC
LIMIT $6`, filter, filter)
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := &EventPropertyResult{EventName: req.EventName, PropertyKey: req.PropertyKey, Values: []EventPropertyValue{}}
	for rows.Next() {
		var value string
		var events, devices, total int64
		if err := rows.Scan(&value, &events, &devices, &total); err != nil {
			return nil, err
		}
		percentage := 0.0
		if total > 0 {
			percentage = roundFloat(float64(events) / float64(total) * 100)
		}
		result.Values = append(result.Values, EventPropertyValue{
			Value: value, Events: events, Devices: devices, Percentage: percentage,
		})
	}
	return result, rows.Err()
}

func (s *analyticsService) Export(ctx context.Context, req ExportRequest) (*ExportResult, error) {
	db, err := s.dataDB()
	if err != nil {
		return nil, err
	}
	table, ok := exportTableName(req.TableName)
	if !ok {
		return nil, fmt.Errorf("%w: unsupported export table", ErrInvalidParam)
	}
	if req.Limit <= 0 || req.Limit > s.cfg.MaxRows {
		req.Limit = s.cfg.MaxRows
	}
	columns, err := exportColumnList(table, req.Columns)
	if err != nil {
		return nil, err
	}
	conditions, args := exportConditions(table, req)
	quotedColumns := make([]string, 0, len(columns))
	for _, column := range columns {
		quotedColumns = append(quotedColumns, fmt.Sprintf("%q", column))
	}
	query := fmt.Sprintf("SELECT %s FROM %s WHERE %s LIMIT $%d",
		strings.Join(quotedColumns, ", "), table, strings.Join(conditions, " AND "), len(args)+1)
	args = append(args, req.Limit+1)
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	actual, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	result := &ExportResult{
		Filename: fmt.Sprintf("%s_%s.csv", table, time.Now().UTC().Format("20060102_150405")),
		Format:   "csv",
		Columns:  actual,
		Rows:     []map[string]any{},
	}
	for rows.Next() {
		if len(result.Rows) >= req.Limit {
			result.Truncated = true
			break
		}
		pointers := make([]any, len(actual))
		values := make([]any, len(actual))
		for i := range values {
			pointers[i] = &values[i]
		}
		if err := rows.Scan(pointers...); err != nil {
			return nil, err
		}
		row := make(map[string]any, len(actual))
		for i, column := range actual {
			row[column] = normalizeSQLValue(values[i])
		}
		result.Rows = append(result.Rows, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	result.RowCount = len(result.Rows)
	return result, nil
}

func (s *analyticsService) ExportCSV(result *ExportResult) ([]byte, error) {
	lines := make([]string, 0, result.RowCount+1)
	lines = append(lines, strings.Join(result.Columns, ","))
	for _, row := range result.Rows {
		record := make([]string, len(result.Columns))
		for i, column := range result.Columns {
			record[i] = csvCell(row[column])
		}
		lines = append(lines, strings.Join(record, ","))
	}
	return []byte(strings.Join(lines, "\n") + "\n"), nil
}

func (s *analyticsService) dataDB() (*sql.DB, error) {
	if s.db != nil {
		return s.db, nil
	}
	if s.repo != nil && s.repo.DB() != nil {
		return s.repo.DB().DB()
	}
	return nil, fmt.Errorf("%w: analytics data source is not configured", ErrForbidden)
}

func exportTableName(value string) (string, bool) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	allowed := map[string]bool{
		"devices":                   true,
		"device_events":             true,
		"experiment_metric_reports": true,
	}
	return normalized, allowed[normalized]
}

func exportColumnList(table string, requested []string) ([]string, error) {
	allowed := exportColumns[table]
	result := make([]string, 0, len(requested))
	for _, raw := range requested {
		column := strings.ToLower(strings.TrimSpace(raw))
		if _, ok := allowed[column]; !ok {
			return nil, fmt.Errorf("%w: export column %q is not allowed", ErrForbidden, raw)
		}
		result = append(result, column)
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("%w: columns are required", ErrInvalidParam)
	}
	return result, nil
}

func exportConditions(table string, req ExportRequest) ([]string, []any) {
	conditions := []string{"1=1"}
	args := make([]any, 0, 6)
	if req.ProjectID != uuid.Nil {
		conditions = append(conditions, fmt.Sprintf("project_id = $%d", len(args)+1))
		args = append(args, req.ProjectID)
	}
	if req.Environment != "" && table != "devices" {
		conditions = append(conditions, fmt.Sprintf("environment = $%d", len(args)+1))
		args = append(args, req.Environment)
	}
	if !req.StartTime.IsZero() && !req.EndTime.IsZero() && req.StartTime.Before(req.EndTime) {
		column := "event_time"
		if table == "experiment_metric_reports" {
			column = "reported_at"
		}
		conditions = append(conditions, fmt.Sprintf("%s >= $%d AND %s < $%d", column, len(args)+1, column, len(args)+2))
		args = append(args, req.StartTime.UTC(), req.EndTime.UTC())
	}
	for _, key := range sortedMapKeys(req.Filters) {
		value := req.Filters[key]
		normalized := strings.ToLower(strings.TrimSpace(key))
		if _, ok := exportColumns[table][normalized]; !ok {
			continue
		}
		conditions = append(conditions, fmt.Sprintf("%s::text = $%d", normalized, len(args)+1))
		args = append(args, value)
	}
	return conditions, args
}

func csvCell(value any) string {
	if value == nil {
		return ""
	}
	if raw, ok := value.([]byte); ok {
		value = string(raw)
	}
	text := fmt.Sprintf("%v", value)
	if strings.ContainsAny(text, ",\n\"") {
		text = `"` + strings.ReplaceAll(text, `"`, `""`) + `"`
	}
	return text
}

func sortedMapKeys(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sortStrings(keys)
	return keys
}

func sortStrings(values []string) {
	for i := 0; i < len(values); i++ {
		for j := i + 1; j < len(values); j++ {
			if values[j] < values[i] {
				values[i], values[j] = values[j], values[i]
			}
		}
	}
}

var exportColumns = map[string]map[string]bool{
	"devices": columnSet("id", "device_id", "project_id", "environment", "manufacturer", "brand", "model",
		"os", "os_version", "rom_version", "app_version", "status", "first_seen_at", "last_seen_at"),
	"device_events": columnSet("id", "event_id", "project_id", "device_id", "environment", "event_name",
		"event_time", "payload", "payload_bytes", "ingested_at"),
	"experiment_metric_reports": columnSet("id", "report_id", "project_id", "experiment_id", "variant_id",
		"metric_name", "value", "count", "device_id", "reported_at", "metadata"),
}

func columnSet(columns ...string) map[string]bool {
	result := make(map[string]bool, len(columns))
	for _, column := range columns {
		result[column] = true
	}
	return result
}

func maxInt64(left, right int64) int64 {
	if left > right {
		return left
	}
	return right
}
