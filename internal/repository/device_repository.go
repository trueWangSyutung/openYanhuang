package repository

import (
	"encoding/json"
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

// DeviceListQuery 设备列表查询条件
type DeviceListQuery struct {
	ProjectID    *uuid.UUID
	Environment  string
	AppID        *uuid.UUID
	Status       string
	DeviceID     string
	Search       string
	OnlineOnly   bool
	OnlineFrom   *time.Time
	CreatedFrom  *time.Time
	CreatedTo    *time.Time
	LastSeenFrom *time.Time
	LastSeenTo   *time.Time
	Page         int
	PageSize     int
}

// DeviceStatsCounts 设备指标聚合查询
type DeviceStatsCounts struct {
	ProjectID   *uuid.UUID
	Environment string
	Total       int64 `gorm:"column:total"`
	Online      int64 `gorm:"column:online"`
	Active24h   int64 `gorm:"column:active24h"`
	Active7d    int64 `gorm:"column:active7d"`
	Active30d   int64 `gorm:"column:active30d"`
	New7d       int64 `gorm:"column:new7d"`
	Events24h   int64 `gorm:"column:events24h"`
}

// DeviceDimensionRow 设备维度统计结果
type DeviceDimensionRow struct {
	Value     string `gorm:"column:dimension_value"`
	Devices   int64  `gorm:"column:devices"`
	Online    int64  `gorm:"column:online"`
	Active7d  int64  `gorm:"column:active_7d"`
	Events24h int64  `gorm:"column:events_24h"`
}

// DeviceEventQuery 埋点事件查询条件
type DeviceEventQuery struct {
	ProjectID   uuid.UUID
	Environment string
	DeviceID    string
	EventName   string
	StartTime   time.Time
	EndTime     time.Time
	BeforeTime  *time.Time
	BeforeID    *uuid.UUID
	Limit       int
}

// DeviceRepository 设备与埋点仓储接口
type DeviceRepository interface {
	Create(device *model.Device) error
	Update(device *model.Device) error
	GetByID(id uuid.UUID) (*model.Device, error)
	GetByExternalID(projectID uuid.UUID, environment, deviceID string) (*model.Device, error)
	Touch(projectID uuid.UUID, environment, deviceID string, now, olderThan time.Time) (bool, error)
	IncrementEventStats(deviceID uuid.UUID, count int64, now time.Time) error
	List(query DeviceListQuery) ([]model.Device, int64, error)
	Stats(query DeviceListQuery, onlineFrom, active24hFrom, active7dFrom, active30dFrom, new7dFrom time.Time) (*DeviceStatsCounts, error)
	DimensionStats(projectID uuid.UUID, environment, column string, onlineFrom, active7dFrom, eventFrom time.Time, topN int) ([]DeviceDimensionRow, error)
	CountEventsSince(projectID uuid.UUID, environment string, since time.Time) (int64, error)
	UpdateStatus(id uuid.UUID, status string) error
	SoftDelete(id uuid.UUID) error
	DeleteHard(id uuid.UUID) error
	CreateEvents(events []model.DeviceEvent) (int64, error)
	EnsurePartition(day time.Time) error
	ListEvents(query DeviceEventQuery) ([]model.DeviceEvent, bool, error)
	GetEvent(id uuid.UUID, eventTime time.Time) (*model.DeviceEvent, error)
	DeleteEventsByDevice(projectID uuid.UUID, environment, deviceID string) error
	DropExpiredPartitions(before time.Time) (int, error)
}

type deviceRepository struct {
	db          *gorm.DB
	partitionMu sync.Mutex
	partitions  map[string]bool
}

func NewDeviceRepository(db *gorm.DB) DeviceRepository {
	return &deviceRepository{db: db, partitions: make(map[string]bool)}
}

func (r *deviceRepository) Create(device *model.Device) error {
	return r.db.Create(device).Error
}

func (r *deviceRepository) Update(device *model.Device) error {
	return r.db.Save(device).Error
}

func (r *deviceRepository) GetByID(id uuid.UUID) (*model.Device, error) {
	var device model.Device
	err := r.db.Preload("App").Where("id = ?", id).First(&device).Error
	if err != nil {
		return nil, err
	}
	return &device, nil
}

func (r *deviceRepository) GetByExternalID(projectID uuid.UUID, environment, deviceID string) (*model.Device, error) {
	var device model.Device
	err := r.db.Where("project_id = ? AND environment = ? AND device_id = ?", projectID, environment, deviceID).First(&device).Error
	if err != nil {
		return nil, err
	}
	return &device, nil
}

func (r *deviceRepository) Touch(projectID uuid.UUID, environment, deviceID string, now, olderThan time.Time) (bool, error) {
	result := r.db.Exec(
		`UPDATE devices
		 SET last_seen_at = ?, updated_at = NOW()
		 WHERE project_id = ? AND environment = ? AND device_id = ?
		   AND deleted_at IS NULL
		   AND status = 'registered'
		   AND consent_granted = TRUE
		   AND (last_seen_at IS NULL OR last_seen_at <= ?)`,
		now, projectID, environment, deviceID, olderThan,
	)
	return result.RowsAffected > 0, result.Error
}

func (r *deviceRepository) IncrementEventStats(id uuid.UUID, count int64, now time.Time) error {
	if count <= 0 {
		return r.db.Model(&model.Device{}).Where("id = ?", id).Update("last_seen_at", now).Error
	}
	return r.db.Model(&model.Device{}).Where("id = ?", id).Updates(map[string]interface{}{
		"last_seen_at": now,
		"event_count":  gorm.Expr("event_count + ?", count),
		"updated_at":   now,
	}).Error
}

func (r *deviceRepository) List(query DeviceListQuery) ([]model.Device, int64, error) {
	tx := r.deviceQuery(query)
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page := query.Page
	pageSize := query.PageSize
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	var devices []model.Device
	err := tx.Preload("App").
		Order("last_seen_at DESC NULLS LAST").
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&devices).Error
	return devices, total, err
}

func (r *deviceRepository) Stats(query DeviceListQuery, onlineFrom, active24hFrom, active7dFrom, active30dFrom, new7dFrom time.Time) (*DeviceStatsCounts, error) {
	tx := r.deviceQuery(query)
	var counts DeviceStatsCounts
	err := tx.Select(`
		COUNT(*) AS total,
		COUNT(*) FILTER (WHERE last_seen_at >= ?) AS online,
		COUNT(*) FILTER (WHERE last_seen_at >= ?) AS active24h,
		COUNT(*) FILTER (WHERE last_seen_at >= ?) AS active7d,
		COUNT(*) FILTER (WHERE last_seen_at >= ?) AS active30d,
		COUNT(*) FILTER (WHERE created_at >= ?) AS new7d
	`, onlineFrom, active24hFrom, active7dFrom, active30dFrom, new7dFrom).Scan(&counts).Error
	return &counts, err
}

func (r *deviceRepository) DimensionStats(projectID uuid.UUID, environment, column string, onlineFrom, active7dFrom, eventFrom time.Time, topN int) ([]DeviceDimensionRow, error) {
	if topN <= 0 || topN > 100 {
		topN = 20
	}
	args := []interface{}{onlineFrom, active7dFrom, eventFrom, projectID}
	where := "d.deleted_at IS NULL AND d.status = 'registered' AND d.project_id = ?"
	if environment != "" {
		where += " AND d.environment = ?"
		args = append(args, environment)
	}
	query := fmt.Sprintf(`
		SELECT COALESCE(NULLIF(d.%s, ''), 'unknown') AS dimension_value,
			COUNT(*) AS devices,
			COUNT(*) FILTER (WHERE d.last_seen_at >= ?) AS online,
			COUNT(*) FILTER (WHERE d.last_seen_at >= ?) AS active7d,
			COALESCE(event_stats.events, 0) AS events24h
		FROM devices d
		LEFT JOIN LATERAL (
			SELECT COUNT(*) AS events
			FROM device_events ev
			WHERE ev.project_id = d.project_id
			  AND ev.environment = d.environment
			  AND ev.device_id = d.device_id
			  AND ev.event_time >= ?
		) event_stats ON TRUE
		WHERE %s
		GROUP BY 1, event_stats.events
		ORDER BY devices DESC
		LIMIT ?`, column, where)
	args = append(args, topN)
	var rows []DeviceDimensionRow
	err := r.db.Raw(query, args...).Scan(&rows).Error
	return rows, err
}

func (r *deviceRepository) CountEventsSince(projectID uuid.UUID, environment string, since time.Time) (int64, error) {
	var count int64
	tx := r.db.Model(&model.DeviceEvent{}).Where("event_time >= ?", since)
	if projectID != uuid.Nil {
		tx = tx.Where("project_id = ?", projectID)
	}
	if environment != "" {
		tx = tx.Where("environment = ?", environment)
	}
	err := tx.Count(&count).Error
	return count, err
}

func (r *deviceRepository) UpdateStatus(id uuid.UUID, status string) error {
	return r.db.Model(&model.Device{}).Where("id = ?", id).Update("status", status).Error
}

func (r *deviceRepository) SoftDelete(id uuid.UUID) error {
	return r.db.Delete(&model.Device{}, id).Error
}

func (r *deviceRepository) DeleteHard(id uuid.UUID) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var device model.Device
		if err := tx.Where("id = ?", id).First(&device).Error; err != nil {
			return err
		}
		if err := tx.Exec(
			"DELETE FROM device_events WHERE project_id = ? AND environment = ? AND device_id = ?",
			device.ProjectID, device.Environment, device.DeviceID,
		).Error; err != nil {
			return err
		}
		return tx.Unscoped().Delete(&model.Device{}, id).Error
	})
}

func (r *deviceRepository) CreateEvents(events []model.DeviceEvent) (int64, error) {
	if len(events) == 0 {
		return 0, nil
	}
	byDate := make(map[time.Time][]model.DeviceEvent)
	for _, event := range events {
		byDate[startOfDay(event.EventTime)] = append(byDate[startOfDay(event.EventTime)], event)
	}
	var inserted int64
	dates := make([]time.Time, 0, len(byDate))
	for date := range byDate {
		dates = append(dates, date)
	}
	sort.Slice(dates, func(i, j int) bool { return dates[i].Before(dates[j]) })
	for _, date := range dates {
		if err := r.EnsurePartition(date); err != nil {
			return inserted, err
		}
		count, err := r.insertEventsForDate(byDate[date])
		inserted += count
		if err != nil {
			return inserted, err
		}
	}
	return inserted, nil
}

func (r *deviceRepository) insertEventsForDate(events []model.DeviceEvent) (int64, error) {
	columns := `(id, event_id, project_id, app_id, device_id, environment, event_name, event_time, payload, payload_bytes, ingested_at)`
	placeholders := make([]string, 0, len(events))
	args := make([]interface{}, 0, len(events)*11)
	parameter := 1
	for _, event := range events {
		payload, err := marshalJSON(event.Payload)
		if err != nil {
			return 0, err
		}
		placeholders = append(placeholders, fmt.Sprintf(
			"($%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d)",
			parameter, parameter+1, parameter+2, parameter+3, parameter+4,
			parameter+5, parameter+6, parameter+7, parameter+8, parameter+9, parameter+10,
		))
		args = append(args, event.ID, event.EventID, event.ProjectID, event.AppID, event.DeviceID,
			event.Environment, event.EventName, event.EventTime, payload, event.PayloadBytes, event.IngestedAt)
		parameter += 11
	}
	query := fmt.Sprintf(
		"INSERT INTO device_events %s VALUES %s ON CONFLICT (event_id, event_time) DO NOTHING",
		columns, strings.Join(placeholders, ","),
	)
	result := r.db.Exec(query, args...)
	return result.RowsAffected, result.Error
}

func (r *deviceRepository) EnsurePartition(day time.Time) error {
	name := partitionTableName(day)
	r.partitionMu.Lock()
	if r.partitions[name] {
		r.partitionMu.Unlock()
		return nil
	}
	r.partitionMu.Unlock()

	from := startOfDay(day)
	to := from.AddDate(0, 0, 1)
	sql := fmt.Sprintf(
		`CREATE TABLE IF NOT EXISTS %s PARTITION OF device_events FOR VALUES FROM ('%s') TO ('%s')`,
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

func (r *deviceRepository) ListEvents(query DeviceEventQuery) ([]model.DeviceEvent, bool, error) {
	limit := query.Limit
	if limit < 1 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	tx := r.db.Model(&model.DeviceEvent{}).
		Select(`id, event_id, project_id, app_id, device_id, environment, event_name, event_time, payload_bytes, ingested_at`).
		Where("project_id = ?", query.ProjectID).
		Where("event_time >= ? AND event_time < ?", query.StartTime, query.EndTime)
	if query.Environment != "" {
		tx = tx.Where("environment = ?", query.Environment)
	}
	if query.DeviceID != "" {
		tx = tx.Where("device_id = ?", query.DeviceID)
	}
	if query.EventName != "" {
		tx = tx.Where("event_name = ?", query.EventName)
	}
	if query.BeforeTime != nil {
		if query.BeforeID != nil {
			tx = tx.Where("(event_time, id) < (?, ?)", *query.BeforeTime, *query.BeforeID)
		} else {
			tx = tx.Where("event_time < ?", *query.BeforeTime)
		}
	}
	var events []model.DeviceEvent
	err := tx.Order("event_time DESC, id DESC").Limit(limit + 1).Find(&events).Error
	if err != nil {
		return nil, false, err
	}
	hasMore := len(events) > limit
	if hasMore {
		events = events[:limit]
	}
	return events, hasMore, nil
}

func (r *deviceRepository) GetEvent(id uuid.UUID, eventTime time.Time) (*model.DeviceEvent, error) {
	var event model.DeviceEvent
	err := r.db.Where("id = ? AND event_time = ?", id, eventTime).First(&event).Error
	if err != nil {
		return nil, err
	}
	return &event, nil
}

func (r *deviceRepository) DeleteEventsByDevice(projectID uuid.UUID, environment, deviceID string) error {
	return r.db.Exec(
		"DELETE FROM device_events WHERE project_id = ? AND environment = ? AND device_id = ?",
		projectID, environment, deviceID,
	).Error
}

func (r *deviceRepository) DropExpiredPartitions(before time.Time) (int, error) {
	rows, err := r.db.Raw(`
		SELECT c.relname
		FROM pg_inherits i
		JOIN pg_class c ON c.oid = i.inhrelid
		JOIN pg_class p ON p.oid = i.inhparent
		WHERE p.relname = 'device_events'
	`).Rows()
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	dropped := 0
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return dropped, err
		}
		day, ok := partitionDateFromName(name)
		if !ok || !day.Before(before) {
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

func (r *deviceRepository) deviceQuery(query DeviceListQuery) *gorm.DB {
	tx := r.db.Model(&model.Device{})
	if query.ProjectID != nil {
		tx = tx.Where("project_id = ?", *query.ProjectID)
	}
	if query.Environment != "" {
		tx = tx.Where("environment = ?", query.Environment)
	}
	if query.AppID != nil {
		tx = tx.Where("app_id = ?", *query.AppID)
	}
	if query.Status != "" {
		tx = tx.Where("status = ?", query.Status)
	}
	if query.DeviceID != "" {
		tx = tx.Where("device_id = ?", query.DeviceID)
	}
	if query.OnlineOnly && query.OnlineFrom != nil {
		tx = tx.Where("last_seen_at >= ?", *query.OnlineFrom)
	}
	if query.CreatedFrom != nil {
		tx = tx.Where("created_at >= ?", *query.CreatedFrom)
	}
	if query.CreatedTo != nil {
		tx = tx.Where("created_at <= ?", *query.CreatedTo)
	}
	if query.LastSeenFrom != nil {
		tx = tx.Where("last_seen_at >= ?", *query.LastSeenFrom)
	}
	if query.LastSeenTo != nil {
		tx = tx.Where("last_seen_at <= ?", *query.LastSeenTo)
	}
	if query.Search != "" {
		like := "%" + escapeLike(query.Search) + "%"
		tx = tx.Where("(brand ILIKE ? OR model ILIKE ? OR os ILIKE ? OR device_id ILIKE ?)", like, like, like, like)
	}
	return tx
}

func startOfDay(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}

var partitionNamePattern = regexp.MustCompile(`^device_events_([0-9]{8})$`)

func partitionTableName(day time.Time) string {
	return "device_events_" + day.UTC().Format("20060102")
}

func partitionDateFromName(name string) (time.Time, bool) {
	matches := partitionNamePattern.FindStringSubmatch(name)
	if len(matches) != 2 {
		return time.Time{}, false
	}
	day, err := time.Parse("20060102", matches[1])
	if err != nil {
		return time.Time{}, false
	}
	return day, true
}

func escapeLike(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, "%", `\%`)
	value = strings.ReplaceAll(value, "_", `\_`)
	return value
}

func marshalJSON(payload model.JSON) ([]byte, error) {
	if payload == nil {
		return []byte("{}"), nil
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal event payload: %w", err)
	}
	return raw, nil
}
