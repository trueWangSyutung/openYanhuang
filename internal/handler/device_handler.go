package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/service"
)

// DeviceHandler 设备注册、指标与埋点上报处理器接口
type DeviceHandler interface {
	Register(c *gin.Context)
	Heartbeat(c *gin.Context)
	ReportEvents(c *gin.Context)
	List(c *gin.Context)
	GetByID(c *gin.Context)
	UpdateStatus(c *gin.Context)
	Delete(c *gin.Context)
	Stats(c *gin.Context)
	DimensionStats(c *gin.Context)
	ResetIdentifier(c *gin.Context)
	Anonymize(c *gin.Context)
	ListEvents(c *gin.Context)
	GetEvent(c *gin.Context)
}

type deviceHandler struct {
	svc *service.Service
}

func NewDeviceHandler(svc *service.Service) DeviceHandler {
	return &deviceHandler{svc: svc}
}

type deviceRegisterRequest struct {
	AppKey       string `json:"app_key"`
	PackageName  string `json:"package_name"`
	DeviceID     string `json:"device_id"`
	Manufacturer string `json:"manufacturer"`
	Brand        string `json:"brand"`
	Model        string `json:"model"`
	OS           string `json:"os"`
	OSVersion    string `json:"os_version"`
	ROMVersion   string `json:"rom_version"`
	AppVersion   string `json:"app_version"`
	Consent      bool   `json:"consent"`
}

type deviceHeartbeatRequest struct {
	AppKey      string `json:"app_key"`
	PackageName string `json:"package_name"`
	DeviceID    string `json:"device_id"`
}

type trackEventRequest struct {
	EventID    string                     `json:"event_id"`
	Name       string                     `json:"event_name"`
	Time       string                     `json:"event_time"`
	Properties map[string]json.RawMessage `json:"properties"`
}

type eventReportRequest struct {
	AppKey       string              `json:"app_key"`
	PackageName  string              `json:"package_name"`
	DeviceID     string              `json:"device_id"`
	AppVersion   string              `json:"app_version"`
	Manufacturer string              `json:"manufacturer"`
	ROMVersion   string              `json:"rom_version"`
	Events       []trackEventRequest `json:"events"`
}

type updateDeviceStatusRequest struct {
	Status string `json:"status"`
}

func (h *deviceHandler) Register(c *gin.Context) {
	projectID, environment, ok := parseDevicePath(c)
	if !ok {
		return
	}
	var req deviceRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	device, err := h.svc.Device.Register(c.Request.Context(), service.DeviceRegistrationRequest{
		ProjectID:    projectID,
		Environment:  environment,
		AppKey:       req.AppKey,
		PackageName:  req.PackageName,
		DeviceID:     req.DeviceID,
		Manufacturer: req.Manufacturer,
		Brand:        req.Brand,
		Model:        req.Model,
		OS:           req.OS,
		OSVersion:    req.OSVersion,
		ROMVersion:   req.ROMVersion,
		AppVersion:   req.AppVersion,
		Consent:      req.Consent,
	})
	if err != nil {
		writeDeviceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": device})
}

func (h *deviceHandler) Heartbeat(c *gin.Context) {
	projectID, environment, ok := parseDevicePath(c)
	if !ok {
		return
	}
	var req deviceHeartbeatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	device, err := h.svc.Device.Heartbeat(c.Request.Context(), service.DeviceHeartbeatRequest{
		ProjectID:   projectID,
		Environment: environment,
		AppKey:      req.AppKey,
		PackageName: req.PackageName,
		DeviceID:    req.DeviceID,
	})
	if err != nil {
		writeDeviceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": device})
}

func (h *deviceHandler) ReportEvents(c *gin.Context) {
	projectID, environment, ok := parseDevicePath(c)
	if !ok {
		return
	}
	var req eventReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	events := make([]service.TrackEventRequest, 0, len(req.Events))
	for _, event := range req.Events {
		events = append(events, service.TrackEventRequest{
			EventID:    event.EventID,
			Name:       event.Name,
			Time:       event.Time,
			Properties: event.Properties,
		})
	}
	result, err := h.svc.Device.ReportEvents(c.Request.Context(), service.EventReportRequest{
		ProjectID:    projectID,
		Environment:  environment,
		AppKey:       req.AppKey,
		PackageName:  req.PackageName,
		DeviceID:     req.DeviceID,
		AppVersion:   req.AppVersion,
		Manufacturer: req.Manufacturer,
		ROMVersion:   req.ROMVersion,
		Events:       events,
	})
	if err != nil {
		writeDeviceError(c, err)
		return
	}
	if h.svc.Metrics != nil {
		h.svc.Metrics.DeviceEvents.Add(float64(result.Accepted))
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

func (h *deviceHandler) List(c *gin.Context) {
	projectID, err := parseUUIDQuery(c, "project_id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "project_id is required"})
		return
	}
	query := service.DeviceListFilters{
		ProjectID:   &projectID,
		Environment: c.Query("environment"),
		Status:      c.Query("status"),
		DeviceID:    c.Query("device_id"),
		Search:      c.Query("q"),
		OnlineOnly:  c.Query("online") == "true",
		Page:        intQuery(c, "page", 1),
		PageSize:    intQuery(c, "page_size", 20),
	}
	if appID, err := parseUUIDQuery(c, "app_id"); err == nil {
		query.AppID = &appID
	}
	query.CreatedFrom, query.CreatedTo = parseTimeRangeQuery(c, "created_from", "created_to")
	query.LastSeenFrom, query.LastSeenTo = parseTimeRangeQuery(c, "last_seen_from", "last_seen_to")

	devices, total, err := h.svc.Device.List(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"items":     devices,
			"total":     total,
			"page":      query.Page,
			"page_size": query.PageSize,
		},
	})
}

func (h *deviceHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	device, err := h.svc.Device.GetByID(c.Request.Context(), id)
	if err != nil {
		writeDeviceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": device})
}

func (h *deviceHandler) UpdateStatus(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req updateDeviceStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	device, err := h.svc.Device.UpdateStatus(c.Request.Context(), id, req.Status)
	if err != nil {
		writeDeviceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": device})
}

func (h *deviceHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	hard := c.Query("hard") == "true"
	if err := h.svc.Device.Delete(c.Request.Context(), id, hard); err != nil {
		writeDeviceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "device deleted"})
}

func (h *deviceHandler) Stats(c *gin.Context) {
	projectID, err := parseUUIDQuery(c, "project_id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "project_id is required"})
		return
	}
	stats, err := h.svc.Device.Stats(c.Request.Context(), service.DeviceStatsFilters{
		ProjectID:   projectID,
		Environment: c.Query("environment"),
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": stats})
}

func (h *deviceHandler) DimensionStats(c *gin.Context) {
	projectID, err := parseUUIDQuery(c, "project_id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "project_id is required"})
		return
	}
	stats, err := h.svc.Device.DimensionStats(c.Request.Context(), service.DeviceDimensionFilters{
		ProjectID:   projectID,
		Environment: c.Query("environment"),
		Dimension:   c.Query("dimension"),
		TopN:        intQuery(c, "top_n", 20),
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": stats})
}

func (h *deviceHandler) ResetIdentifier(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req struct {
		DeviceID string `json:"device_id"`
	}
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	result, err := h.svc.Device.ResetDeviceIdentifier(c.Request.Context(), id, req.DeviceID)
	if err != nil {
		writeDeviceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

func (h *deviceHandler) Anonymize(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	result, err := h.svc.Device.AnonymizeDevice(c.Request.Context(), id)
	if err != nil {
		writeDeviceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

func (h *deviceHandler) ListEvents(c *gin.Context) {
	projectID, err := parseUUIDQuery(c, "project_id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "project_id is required"})
		return
	}
	query := service.DeviceEventFilters{
		ProjectID:   projectID,
		Environment: c.Query("environment"),
		DeviceID:    c.Query("device_id"),
		EventName:   c.Query("event_name"),
		Limit:       intQuery(c, "limit", 50),
	}
	query.StartTime, query.EndTime = parseTimeRangeQuery(c, "start_time", "end_time")
	if raw := c.Query("before_time"); raw != "" {
		parsed, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid before_time"})
			return
		}
		query.BeforeTime = &parsed
	}
	if raw := c.Query("before_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid before_id"})
			return
		}
		query.BeforeID = &parsed
	}
	page, err := h.svc.Device.ListEvents(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": page})
}

func (h *deviceHandler) GetEvent(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	eventTime, err := time.Parse(time.RFC3339Nano, c.Query("event_time"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "event_time is required"})
		return
	}
	event, err := h.svc.Device.GetEvent(c.Request.Context(), id, eventTime)
	if err != nil {
		writeDeviceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": event})
}

func parseDevicePath(c *gin.Context) (uuid.UUID, string, bool) {
	projectID, err := uuid.Parse(c.Param("project_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project_id"})
		return uuid.Nil, "", false
	}
	environment := c.Param("environment")
	if environment == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "environment is required"})
		return uuid.Nil, "", false
	}
	return projectID, environment, true
}

func parseUUIDQuery(c *gin.Context, key string) (uuid.UUID, error) {
	return uuid.Parse(c.Query(key))
}

func intQuery(c *gin.Context, key string, fallback int) int {
	raw := c.Query(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}

func parseTimeRangeQuery(c *gin.Context, startKey, endKey string) (*time.Time, *time.Time) {
	var start, end *time.Time
	if raw := c.Query(startKey); raw != "" {
		if parsed, err := time.Parse(time.RFC3339Nano, raw); err == nil {
			start = &parsed
		}
	}
	if raw := c.Query(endKey); raw != "" {
		if parsed, err := time.Parse(time.RFC3339Nano, raw); err == nil {
			end = &parsed
		}
	}
	return start, end
}

func writeDeviceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidApp):
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrConsentRequired):
		c.JSON(http.StatusForbidden, gin.H{"code": "CONSENT_REQUIRED", "error": err.Error()})
	case errors.Is(err, service.ErrDeviceDisabled):
		c.JSON(http.StatusForbidden, gin.H{"code": "DEVICE_DISABLED", "error": err.Error()})
	case errors.Is(err, service.ErrDeviceNotRegistered):
		c.JSON(http.StatusNotFound, gin.H{"code": "DEVICE_NOT_REGISTERED", "error": err.Error()})
	case errors.Is(err, service.ErrEventValueTooLarge):
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"code": "EVENT_VALUE_TOO_LARGE", "error": err.Error()})
	case errors.Is(err, service.ErrTooManyEvents):
		c.JSON(http.StatusTooManyRequests, gin.H{"code": "TOO_MANY_EVENTS", "error": err.Error()})
	case errors.Is(err, service.ErrInvalidParam):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "device not found"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "device operation failed"})
	}
}
