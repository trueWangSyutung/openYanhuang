package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/service"
)

type AIHandler interface {
	Status(c *gin.Context)
	ListModels(c *gin.Context)
	CreateModel(c *gin.Context)
	UpdateModel(c *gin.Context)
	DeleteModel(c *gin.Context)
	TestModel(c *gin.Context)
	Usage(c *gin.Context)
	ListQuotas(c *gin.Context)
	SetQuota(c *gin.Context)
	GenerateNL2SQL(c *gin.Context)
	ExecuteNL2SQL(c *gin.Context)
	ExperimentInsight(c *gin.Context)
	ApprovalSummary(c *gin.Context)
	ConfigProposal(c *gin.Context)
	EvaluateGolden(c *gin.Context)
	ListAlerts(c *gin.Context)
	RunInspection(c *gin.Context)
	AgentChatStream(c *gin.Context)
}

type aiHandler struct {
	h   *Handler
	svc *service.Service
}

func NewAIHandler(h *Handler) AIHandler {
	return &aiHandler{h: h, svc: h.svc}
}

func (h *aiHandler) Status(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": h.svc.AI.Status()})
}

func (h *aiHandler) ListModels(c *gin.Context) {
	models, err := h.svc.AI.ListModels()
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": models})
}

func (h *aiHandler) CreateModel(c *gin.Context) {
	var req service.AIModelInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	model, err := h.svc.AI.CreateModel(req)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": model})
}

func (h *aiHandler) UpdateModel(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req service.AIModelInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	model, err := h.svc.AI.UpdateModel(id, req)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": model})
}

func (h *aiHandler) DeleteModel(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.AI.DeleteModel(id); err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "AI model deleted"})
}

func (h *aiHandler) TestModel(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	result, err := h.svc.AI.TestModel(c.Request.Context(), id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

func (h *aiHandler) Usage(c *gin.Context) {
	days := intQuery(c, "days", 30)
	var projectID *uuid.UUID
	if raw := c.Query("project_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project_id"})
			return
		}
		projectID = &id
	}
	stats, err := h.svc.AI.UsageStats(days, projectID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": stats})
}

func (h *aiHandler) ListQuotas(c *gin.Context) {
	quotas, err := h.svc.AI.ListQuotas()
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": quotas})
}

func (h *aiHandler) SetQuota(c *gin.Context) {
	var req service.AIQuotaInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	quota, err := h.svc.AI.SetQuota(req)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": quota})
}

func (h *aiHandler) GenerateNL2SQL(c *gin.Context) {
	var req service.AINL2SQLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !h.h.requireProjectAccess(c, req.ProjectID, "analytics", "read") {
		return
	}
	proposal, err := h.svc.AI.GenerateNL2SQL(c.Request.Context(), req, currentUserID(c))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": proposal})
}

func (h *aiHandler) ExecuteNL2SQL(c *gin.Context) {
	var req service.AINL2SQLExecuteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !h.h.requireProjectAccess(c, req.ProjectID, "analytics", "read") {
		return
	}
	result, err := h.svc.AI.ExecuteNL2SQL(c.Request.Context(), req, currentUserID(c))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

func (h *aiHandler) ExperimentInsight(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	experiment, err := h.svc.Experiment.GetByID(id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	if !h.h.requireProjectAccess(c, experiment.ProjectID, "experiment", "read") {
		return
	}
	result, err := h.svc.AI.ExperimentInsight(c.Request.Context(), id, currentUserID(c))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

func (h *aiHandler) ApprovalSummary(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ticket, err := h.svc.Approval.GetTicketByID(id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	if !h.h.requireProjectAccess(c, ticket.ProjectID, "approval", "read") {
		return
	}
	result, err := h.svc.AI.ApprovalSummary(c.Request.Context(), id, currentUserID(c))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

func (h *aiHandler) ConfigProposal(c *gin.Context) {
	var req service.AIConfigProposalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !h.h.requireProjectAccess(c, req.ProjectID, "config_item", "create") {
		return
	}
	result, err := h.svc.AI.ConfigProposal(c.Request.Context(), req, currentUserID(c))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

func (h *aiHandler) EvaluateGolden(c *gin.Context) {
	result, err := h.svc.AI.EvaluateGolden(c.Request.Context(), currentUserID(c))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

func (h *aiHandler) ListAlerts(c *gin.Context) {
	var projectID *uuid.UUID
	if raw := c.Query("project_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project_id"})
			return
		}
		projectID = &id
	}
	items, total, err := h.svc.AI.ListInspectionAlerts(projectID, intQuery(c, "page", 1), intQuery(c, "page_size", 20))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"items": items, "total": total}})
}

func (h *aiHandler) RunInspection(c *gin.Context) {
	result, err := h.svc.AI.RunInspection(c.Request.Context())
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

func (h *aiHandler) AgentChatStream(c *gin.Context) {
	var req service.AIAgentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.ProjectID != nil && *req.ProjectID != uuid.Nil {
		if !h.h.requireProjectAccess(c, *req.ProjectID, "project", "read") {
			return
		}
	}
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	flusher, _ := c.Writer.(http.Flusher)
	writeEvent := func(event string, payload interface{}) error {
		data, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event, data); err != nil {
			return err
		}
		if flusher != nil {
			flusher.Flush()
		}
		return nil
	}
	result, err := h.svc.AI.AgentChatStream(c.Request.Context(), req, currentUserID(c), func(delta string) error {
		return writeEvent("token", gin.H{"delta": delta})
	})
	if err != nil {
		_ = writeEvent("error", gin.H{"error": err.Error()})
		return
	}
	_ = writeEvent("done", result)
}
