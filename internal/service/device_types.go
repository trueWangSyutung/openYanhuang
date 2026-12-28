package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
)

// DeviceService 设备注册、存活指标与埋点上报服务接口
type DeviceService interface {
	Register(ctx context.Context, req DeviceRegistrationRequest) (*model.Device, error)
	Heartbeat(ctx context.Context, req DeviceHeartbeatRequest) (*model.Device, error)
	ReportEvents(ctx context.Context, req EventReportRequest) (*EventReportResult, error)
	Touch(projectID uuid.UUID, environment, deviceID string, now time.Time) error

	List(ctx context.Context, query DeviceListFilters) ([]model.Device, int64, error)
	GetByID(ctx context.Context, id uuid.UUID) (*model.Device, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) (*model.Device, error)
	Delete(ctx context.Context, id uuid.UUID, hard bool) error
	Stats(ctx context.Context, query DeviceStatsFilters) (*DeviceStats, error)
	ListEvents(ctx context.Context, query DeviceEventFilters) (*DeviceEventPage, error)
	GetEvent(ctx context.Context, id uuid.UUID, eventTime time.Time) (*model.DeviceEvent, error)
	StartMaintenance(ctx context.Context) error
}

// DeviceRegistrationRequest 设备注册请求
type DeviceRegistrationRequest struct {
	ProjectID   uuid.UUID
	Environment string
	AppKey      string
	PackageName string
	DeviceID    string
	Brand       string
	Model       string
	OS          string
	OSVersion   string
	AppVersion  string
	Consent     bool
}

// DeviceHeartbeatRequest 设备心跳请求
type DeviceHeartbeatRequest struct {
	ProjectID   uuid.UUID
	Environment string
	AppKey      string
	PackageName string
	DeviceID    string
}

// TrackEventRequest KV 埋点事件
type TrackEventRequest struct {
	EventID    string
	Name       string
	Time       string
	Properties map[string]json.RawMessage
}

// EventReportRequest 批量埋点上报请求
type EventReportRequest struct {
	ProjectID   uuid.UUID
	Environment string
	AppKey      string
	PackageName string
	DeviceID    string
	AppVersion  string
	Events      []TrackEventRequest
}

// EventReportResult 埋点上报结果
type EventReportResult struct {
	Accepted  int `json:"accepted"`
	Duplicate int `json:"duplicate"`
}

// DeviceListFilters 设备列表筛选条件
type DeviceListFilters struct {
	ProjectID    *uuid.UUID
	Environment  string
	AppID        *uuid.UUID
	Status       string
	DeviceID     string
	Search       string
	OnlineOnly   bool
	CreatedFrom  *time.Time
	CreatedTo    *time.Time
	LastSeenFrom *time.Time
	LastSeenTo   *time.Time
	Page         int
	PageSize     int
}

// DeviceStatsFilters 设备指标筛选条件
type DeviceStatsFilters struct {
	ProjectID   uuid.UUID
	Environment string
}

// DeviceStats 设备注册与活跃指标
type DeviceStats struct {
	ProjectID              uuid.UUID `json:"project_id"`
	Environment            string    `json:"environment,omitempty"`
	TotalRegistered        int64     `json:"total_registered"`
	OnlineDevices          int64     `json:"online_devices"`
	SurvivalRate           float64   `json:"survival_rate"`
	Active1d               int64     `json:"active_1d"`
	Active7d               int64     `json:"active_7d"`
	Active30d              int64     `json:"active_30d"`
	NewDevices7d           int64     `json:"new_devices_7d"`
	Events24h              int64     `json:"events_24h"`
	OnlineThresholdMinutes int       `json:"online_threshold_minutes"`
	GeneratedAt            time.Time `json:"generated_at"`
}

// DeviceEventFilters 埋点事件查询条件
type DeviceEventFilters struct {
	ProjectID   uuid.UUID
	Environment string
	DeviceID    string
	EventName   string
	StartTime   *time.Time
	EndTime     *time.Time
	BeforeTime  *time.Time
	BeforeID    *uuid.UUID
	Limit       int
}

// DeviceEventPage 埋点事件游标分页结果
type DeviceEventPage struct {
	Items     []model.DeviceEvent `json:"items"`
	HasMore   bool                `json:"has_more"`
	StartTime time.Time           `json:"start_time"`
	EndTime   time.Time           `json:"end_time"`
}
