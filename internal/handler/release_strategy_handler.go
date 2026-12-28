package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/service"
)

// ReleaseStrategyHandler 放量策略处理器接口
type ReleaseStrategyHandler interface {
	Create(c *gin.Context)
	GetByID(c *gin.Context)
	ListByProject(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
}

type releaseStrategyHandler struct {
	svc *service.Service
}

func NewReleaseStrategyHandler(svc *service.Service) ReleaseStrategyHandler {
	return &releaseStrategyHandler{svc: svc}
}

type CreateReleaseStrategyRequest struct {
	Name              string             `json:"name" binding:"required"`
	ProjectID         string             `json:"project_id"`
	ConfigGroupID     string             `json:"config_group_id" binding:"required"`
	Environment       string             `json:"environment" binding:"required"`
	Priority          int                `json:"priority"`
	RolloutPercentage int                `json:"rollout_percentage"`
	HashSalt          string             `json:"hash_salt"`
	Enabled           *bool              `json:"enabled"`
	StartTime         *time.Time         `json:"start_time"`
	EndTime           *time.Time         `json:"end_time"`
	Conditions        []ConditionRequest `json:"conditions"`
	Overrides         []OverrideRequest  `json:"overrides"`
	Whitelists        []WhitelistRequest `json:"whitelists"`
}

type UpdateReleaseStrategyRequest struct {
	Name              string             `json:"name" binding:"required"`
	ConfigGroupID     string             `json:"config_group_id"`
	Environment       string             `json:"environment" binding:"required"`
	Priority          int                `json:"priority"`
	RolloutPercentage int                `json:"rollout_percentage"`
	HashSalt          string             `json:"hash_salt"`
	Enabled           *bool              `json:"enabled"`
	StartTime         *time.Time         `json:"start_time"`
	EndTime           *time.Time         `json:"end_time"`
	Conditions        []ConditionRequest `json:"conditions"`
	Overrides         []OverrideRequest  `json:"overrides"`
	Whitelists        []WhitelistRequest `json:"whitelists"`
}

type ConditionRequest struct {
	Dimension string   `json:"dimension" binding:"required"`
	Operator  string   `json:"operator" binding:"required"`
	Values    []string `json:"values" binding:"required"`
}

type OverrideRequest struct {
	ConfigKey string `json:"config_key" binding:"required"`
	Value     string `json:"value" binding:"required"`
}

type WhitelistRequest struct {
	Type   string   `json:"type" binding:"required"`
	Values []string `json:"values" binding:"required"`
}

func toStrategyConditions(reqs []ConditionRequest) []model.StrategyCondition {
	if reqs == nil {
		return nil
	}
	out := make([]model.StrategyCondition, 0, len(reqs))
	for _, cond := range reqs {
		out = append(out, model.StrategyCondition{
			Dimension: cond.Dimension,
			Operator:  cond.Operator,
			Values:    cond.Values,
		})
	}
	return out
}

func toStrategyOverrides(reqs []OverrideRequest) []model.StrategyOverride {
	if reqs == nil {
		return nil
	}
	out := make([]model.StrategyOverride, 0, len(reqs))
	for _, override := range reqs {
		out = append(out, model.StrategyOverride{
			ConfigKey: override.ConfigKey,
			Value:     override.Value,
		})
	}
	return out
}

func toStrategyWhitelists(reqs []WhitelistRequest) []model.Whitelist {
	if reqs == nil {
		return nil
	}
	out := make([]model.Whitelist, 0, len(reqs))
	for _, whitelist := range reqs {
		out = append(out, model.Whitelist{
			Type:   whitelist.Type,
			Values: whitelist.Values,
		})
	}
	return out
}

func (h *releaseStrategyHandler) Create(c *gin.Context) {
	var req CreateReleaseStrategyRequest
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

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	// 构建策略对象
	strategy := &model.ReleaseStrategy{
		Name:              req.Name,
		ProjectID:         projectID,
		ConfigGroupID:     configGroupID,
		Environment:       req.Environment,
		Priority:          req.Priority,
		RolloutPercentage: req.RolloutPercentage,
		HashSalt:          req.HashSalt,
		Enabled:           enabled,
		StartTime:         req.StartTime,
		EndTime:           req.EndTime,
		CreatedBy:         userID.(uuid.UUID),
		Conditions:        toStrategyConditions(req.Conditions),
		Overrides:         toStrategyOverrides(req.Overrides),
		Whitelists:        toStrategyWhitelists(req.Whitelists),
	}

	created, err := h.svc.ReleaseStrategy.Create(strategy)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": created,
	})
}

func (h *releaseStrategyHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	strategy, err := h.svc.ReleaseStrategy.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "release strategy not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": strategy,
	})
}

func (h *releaseStrategyHandler) ListByProject(c *gin.Context) {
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

	strategies, total, err := h.svc.ReleaseStrategy.ListByProject(projectID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"items":     strategies,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

func (h *releaseStrategyHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req UpdateReleaseStrategyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var configGroupID *uuid.UUID
	if req.ConfigGroupID != "" {
		parsed, err := uuid.Parse(req.ConfigGroupID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid config_group_id"})
			return
		}
		configGroupID = &parsed
	}

	input := &service.ReleaseStrategyUpdateInput{
		Name:              req.Name,
		ConfigGroupID:     configGroupID,
		Environment:       req.Environment,
		Priority:          req.Priority,
		RolloutPercentage: req.RolloutPercentage,
		HashSalt:          req.HashSalt,
		Enabled:           req.Enabled,
		StartTime:         req.StartTime,
		EndTime:           req.EndTime,
		Conditions:        toStrategyConditions(req.Conditions),
		Overrides:         toStrategyOverrides(req.Overrides),
		Whitelists:        toStrategyWhitelists(req.Whitelists),
	}

	updated, err := h.svc.ReleaseStrategy.Update(id, input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": updated,
	})
}

func (h *releaseStrategyHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.svc.ReleaseStrategy.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "release strategy deleted",
	})
}
