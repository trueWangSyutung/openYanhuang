package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/service"
)

// ExperimentMetricHandler 实验指标处理器接口
type ExperimentMetricHandler interface {
	Report(c *gin.Context)
	Dashboard(c *gin.Context)
}

type experimentMetricHandler struct {
	h   *Handler
	svc *service.Service
}

func NewExperimentMetricHandler(h *Handler) ExperimentMetricHandler {
	return &experimentMetricHandler{h: h, svc: h.svc}
}

type metricReportRequest struct {
	ProjectID   string                 `json:"project_id" binding:"required"`
	AppKey      string                 `json:"app_key" binding:"required"`
	PackageName string                 `json:"package_name" binding:"required"`
	DeviceID    string                 `json:"device_id"`
	VariantID   string                 `json:"variant_id" binding:"required"`
	MetricName  string                 `json:"metric_name" binding:"required"`
	Value       float64                `json:"value"`
	Count       int64                  `json:"count"`
	ReportID    string                 `json:"report_id"`
	ReportedAt  string                 `json:"reported_at"`
	Metadata    map[string]interface{} `json:"metadata"`
}

func (h *experimentMetricHandler) Report(c *gin.Context) {
	experimentID, err := uuid.Parse(c.Param("experiment_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid experiment_id"})
		return
	}
	var req metricReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	projectID, err := uuid.Parse(req.ProjectID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project_id"})
		return
	}
	if _, err := h.svc.Config.ValidateApp(projectID, req.AppKey, req.PackageName); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	var variantID uuid.UUID
	if err := variantID.UnmarshalText([]byte(req.VariantID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid variant_id"})
		return
	}
	var reportedAt time.Time
	if req.ReportedAt != "" {
		reportedAt, err = time.Parse(time.RFC3339Nano, req.ReportedAt)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid reported_at"})
			return
		}
	}
	result, err := h.svc.ExperimentMetric.Report(service.ExperimentMetricInput{
		ProjectID: projectID, ExperimentID: experimentID, VariantID: variantID,
		MetricName: req.MetricName, Value: req.Value, Count: req.Count, DeviceID: req.DeviceID,
		ReportID: req.ReportID, ReportedAt: reportedAt, Metadata: req.Metadata,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	if h.svc.Metrics != nil {
		h.svc.Metrics.ExperimentMetrics.Inc()
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

func (h *experimentMetricHandler) Dashboard(c *gin.Context) {
	experimentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	experiment, err := h.svc.Experiment.GetByID(experimentID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "experiment not found"})
		return
	}
	if !h.h.requireProjectAccess(c, experiment.ProjectID, "experiment", "read") {
		return
	}
	start, end := parseOptionalTimeRange(c)
	confidence := 0.95
	if raw := c.Query("confidence"); raw != "" {
		value, err := strconv.ParseFloat(raw, 64)
		if err == nil && value > 0 && value < 1 {
			confidence = value
		}
	}
	dashboard, err := h.svc.ExperimentMetric.Dashboard(experimentID, start, end, confidence)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": dashboard})
}
