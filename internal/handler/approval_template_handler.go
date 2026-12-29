package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/service"
)

type ApprovalTemplateHandler interface {
	List(c *gin.Context)
	GetByID(c *gin.Context)
	Create(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
	Install(c *gin.Context)
}

type approvalTemplateHandler struct {
	h   *Handler
	svc *service.Service
}

func NewApprovalTemplateHandler(h *Handler) ApprovalTemplateHandler {
	return &approvalTemplateHandler{h: h, svc: h.svc}
}

type approvalTemplateRequest struct {
	Name           string         `json:"name" binding:"required"`
	Code           string         `json:"code" binding:"required"`
	Description    string         `json:"description"`
	Category       string         `json:"category"`
	ApprovalType   string         `json:"approval_type" binding:"required"`
	Environment    string         `json:"environment"`
	Priority       string         `json:"priority"`
	Mode           string         `json:"mode"`
	TimeoutSeconds int            `json:"timeout_seconds"`
	TimeoutAction  string         `json:"timeout_action"`
	Official       bool           `json:"official"`
	Definition     map[string]any `json:"definition" binding:"required"`
}

func (h *approvalTemplateHandler) List(c *gin.Context) {
	items, total, err := h.svc.ApprovalTemplate.List(
		c.Query("category"), c.Query("search"), intQuery(c, "page", 1), intQuery(c, "page_size", 20),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"items": items, "total": total}})
}

func (h *approvalTemplateHandler) GetByID(c *gin.Context) {
	template, ok := h.loadTemplate(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": template})
}

func (h *approvalTemplateHandler) Create(c *gin.Context) {
	var req approvalTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	template, err := h.svc.ApprovalTemplate.Create(&model.ApprovalTemplate{
		Name: req.Name, Code: req.Code, Description: req.Description, Category: req.Category,
		ApprovalType: req.ApprovalType, Environment: defaultString(req.Environment, "*"),
		Priority: defaultString(req.Priority, "normal"), Mode: defaultString(req.Mode, "serial"),
		TimeoutSeconds: req.TimeoutSeconds, TimeoutAction: defaultString(req.TimeoutAction, "hold"),
		Definition: model.RawJSON(mustJSON(req.Definition)), Official: req.Official,
		CreatedBy: currentUserID(c),
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": template})
}

func (h *approvalTemplateHandler) Update(c *gin.Context) {
	existing, ok := h.loadTemplate(c)
	if !ok {
		return
	}
	var req approvalTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	template, err := h.svc.ApprovalTemplate.Update(existing.ID, &model.ApprovalTemplate{
		Name: req.Name, Code: req.Code, Description: req.Description, Category: req.Category,
		ApprovalType: req.ApprovalType, Environment: req.Environment, Priority: req.Priority,
		Mode: req.Mode, TimeoutSeconds: req.TimeoutSeconds, TimeoutAction: req.TimeoutAction,
		Definition: model.RawJSON(mustJSON(req.Definition)), Official: req.Official,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": template})
}

func (h *approvalTemplateHandler) Delete(c *gin.Context) {
	existing, ok := h.loadTemplate(c)
	if !ok {
		return
	}
	if err := h.svc.ApprovalTemplate.Delete(existing.ID); err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "approval template deleted"})
}

func (h *approvalTemplateHandler) Install(c *gin.Context) {
	projectID, err := uuid.Parse(c.Param("project_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project_id"})
		return
	}
	if !h.requirePermission(c, projectID, "approval_rule", "create") {
		return
	}
	templateID, err := uuid.Parse(c.Param("template_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid template_id"})
		return
	}
	rule, err := h.svc.ApprovalTemplate.Install(projectID, templateID, currentUserID(c))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": rule})
}

func (h *approvalTemplateHandler) loadTemplate(c *gin.Context) (*model.ApprovalTemplate, bool) {
	id, err := uuid.Parse(c.Param("template_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid template_id"})
		return nil, false
	}
	template, err := h.svc.ApprovalTemplate.GetByID(id)
	if err != nil {
		writeServiceError(c, err)
		return nil, false
	}
	return template, true
}

func (h *approvalTemplateHandler) requirePermission(c *gin.Context, projectID uuid.UUID, resource, action string) bool {
	return h.h.requireProjectAccess(c, projectID, resource, action)
}

func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func mustJSON(value any) json.RawMessage {
	encoded, err := json.Marshal(value)
	if err != nil {
		return json.RawMessage(`{}`)
	}
	return encoded
}
