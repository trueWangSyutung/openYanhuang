package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/service"
)

// ExperimentHandler 实验处理器接口
type ExperimentHandler interface {
	Create(c *gin.Context)
	GetByID(c *gin.Context)
	ListByProject(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
	Start(c *gin.Context)
	Pause(c *gin.Context)
	Resume(c *gin.Context)
	Terminate(c *gin.Context)
	Conclude(c *gin.Context)
}

type experimentHandler struct {
	svc *service.Service
}

func NewExperimentHandler(svc *service.Service) ExperimentHandler {
	return &experimentHandler{svc: svc}
}

type CreateExperimentRequest struct {
	Name          string             `json:"name" binding:"required"`
	ProjectID     string             `json:"project_id"`
	ConfigGroupID string             `json:"config_group_id" binding:"required"`
	Environment   string             `json:"environment" binding:"required"`
	Description   string             `json:"description"`
	Hypothesis    string             `json:"hypothesis"`
	Variants      []VariantRequest   `json:"variants" binding:"required"`
	Targeting     []TargetingRequest `json:"targeting"`
	Metrics       []MetricRequest    `json:"metrics"`
}

type UpdateExperimentRequest struct {
	Name          string             `json:"name" binding:"required"`
	ConfigGroupID string             `json:"config_group_id"`
	Environment   string             `json:"environment" binding:"required"`
	Description   string             `json:"description"`
	Hypothesis    string             `json:"hypothesis"`
	Variants      []VariantRequest   `json:"variants"`
	Targeting     []TargetingRequest `json:"targeting"`
	Metrics       []MetricRequest    `json:"metrics"`
}

type VariantRequest struct {
	Name          string                 `json:"name" binding:"required"`
	IsControl     bool                   `json:"is_control"`
	ConfigValues  map[string]interface{} `json:"config_values"`
	TrafficWeight int                    `json:"traffic_weight"`
}

type TargetingRequest struct {
	Dimension string   `json:"dimension" binding:"required"`
	Operator  string   `json:"operator" binding:"required"`
	Values    []string `json:"values" binding:"required"`
}

type MetricRequest struct {
	Name        string `json:"name" binding:"required"`
	Type        string `json:"type" binding:"required"`
	Unit        string `json:"unit"`
	Aggregation string `json:"aggregation" binding:"required"`
	IsPrimary   bool   `json:"is_primary"`
}

type ConcludeRequest struct {
	WinningVariantID string `json:"winning_variant_id" binding:"required"`
}

func (h *experimentHandler) Create(c *gin.Context) {
	var req CreateExperimentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	projectIDStr := c.Param("project_id")
	if projectIDStr == "" {
		projectIDStr = req.ProjectID
	}
	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project_id"})
		return
	}

	configGroupID, err := uuid.Parse(req.ConfigGroupID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid config_group_id"})
		return
	}

	// 从上下文获取用户ID
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// 构建实验对象
	experiment := &model.Experiment{
		Name:          req.Name,
		ProjectID:     projectID,
		ConfigGroupID: configGroupID,
		Environment:   req.Environment,
		Description:   req.Description,
		Hypothesis:    req.Hypothesis,
		CreatedBy:     userID.(uuid.UUID),
	}

	// 构建变体
	for _, v := range req.Variants {
		experiment.Variants = append(experiment.Variants, model.Variant{
			Name:          v.Name,
			IsControl:     v.IsControl,
			ConfigValues:  model.JSON(v.ConfigValues),
			TrafficWeight: v.TrafficWeight,
		})
	}

	// 构建定向
	for _, t := range req.Targeting {
		experiment.Targeting = append(experiment.Targeting, model.ExperimentTargeting{
			Dimension: t.Dimension,
			Operator:  t.Operator,
			Values:    t.Values,
		})
	}

	// 构建指标
	for _, m := range req.Metrics {
		experiment.Metrics = append(experiment.Metrics, model.ExperimentMetric{
			Name:        m.Name,
			Type:        m.Type,
			Unit:        m.Unit,
			Aggregation: m.Aggregation,
			IsPrimary:   m.IsPrimary,
		})
	}

	created, err := h.svc.Experiment.Create(experiment)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": created,
	})
}

func (h *experimentHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	experiment, err := h.svc.Experiment.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "experiment not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": experiment,
	})
}

func (h *experimentHandler) ListByProject(c *gin.Context) {
	projectIDStr := c.Param("project_id")
	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project_id"})
		return
	}

	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "20")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	experiments, total, err := h.svc.Experiment.ListByProject(projectID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"items":     experiments,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

func (h *experimentHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req UpdateExperimentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input := &service.ExperimentUpdateInput{
		Name:        req.Name,
		Description: req.Description,
		Hypothesis:  req.Hypothesis,
		Environment: req.Environment,
	}

	if req.ConfigGroupID != "" {
		configGroupID, err := uuid.Parse(req.ConfigGroupID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid config_group_id"})
			return
		}
		input.ConfigGroupID = &configGroupID
	}

	if req.Variants != nil {
		variants := make([]model.Variant, 0, len(req.Variants))
		for _, v := range req.Variants {
			configValues := v.ConfigValues
			if configValues == nil {
				configValues = map[string]interface{}{}
			}
			variants = append(variants, model.Variant{
				Name:          v.Name,
				IsControl:     v.IsControl,
				ConfigValues:  model.JSON(configValues),
				TrafficWeight: v.TrafficWeight,
			})
		}
		input.Variants = variants
	}

	if req.Targeting != nil {
		targeting := make([]model.ExperimentTargeting, 0, len(req.Targeting))
		for _, t := range req.Targeting {
			targeting = append(targeting, model.ExperimentTargeting{
				Dimension: t.Dimension,
				Operator:  t.Operator,
				Values:    t.Values,
			})
		}
		input.Targeting = targeting
	}

	if req.Metrics != nil {
		metrics := make([]model.ExperimentMetric, 0, len(req.Metrics))
		for _, m := range req.Metrics {
			metrics = append(metrics, model.ExperimentMetric{
				Name:        m.Name,
				Type:        m.Type,
				Unit:        m.Unit,
				Aggregation: m.Aggregation,
				IsPrimary:   m.IsPrimary,
			})
		}
		input.Metrics = metrics
	}

	updated, err := h.svc.Experiment.Update(id, input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": updated,
	})
}

func (h *experimentHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.svc.Experiment.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "experiment deleted",
	})
}

func (h *experimentHandler) Start(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.svc.Experiment.Start(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "experiment started",
	})
}

func (h *experimentHandler) Pause(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.svc.Experiment.Pause(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "experiment paused",
	})
}

func (h *experimentHandler) Resume(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.svc.Experiment.Resume(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "experiment resumed",
	})
}

func (h *experimentHandler) Terminate(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.svc.Experiment.Terminate(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "experiment terminated",
	})
}

func (h *experimentHandler) Conclude(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req ConcludeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	winningVariantID, err := uuid.Parse(req.WinningVariantID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid winning_variant_id"})
		return
	}

	if err := h.svc.Experiment.Conclude(id, winningVariantID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "experiment concluded",
	})
}
