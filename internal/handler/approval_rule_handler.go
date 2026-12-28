package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/service"
)

// ApprovalRuleHandler 审批规则处理器接口
type ApprovalRuleHandler interface {
	Create(c *gin.Context)
	List(c *gin.Context)
	GetByID(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
}

type approvalRuleHandler struct {
	h   *Handler
	svc *service.Service
}

func NewApprovalRuleHandler(h *Handler) ApprovalRuleHandler {
	return &approvalRuleHandler{h: h, svc: h.svc}
}

type approvalRuleRequest struct {
	Name             string   `json:"name" binding:"required"`
	Type             string   `json:"type" binding:"required"`
	Environment      string   `json:"environment"`
	Priority         string   `json:"priority"`
	Mode             string   `json:"mode" binding:"required"`
	TimeoutSeconds   int      `json:"timeout_seconds"`
	TimeoutAction    string   `json:"timeout_action"`
	Enabled          *bool    `json:"enabled"`
	NotifyChannelIDs []string `json:"notify_channel_ids"`
	Steps            []struct {
		Order      int    `json:"order"`
		ApproverID string `json:"approver_id"`
		RoleCode   string `json:"role_code"`
		Required   *bool  `json:"required"`
	} `json:"steps"`
}

func (h *approvalRuleHandler) Create(c *gin.Context) {
	projectID, ok := parseProjectPath(c)
	if !ok || !h.h.requireProjectAccess(c, projectID, "approval_rule", "create") {
		return
	}
	var req approvalRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	rule, err := h.svc.ApprovalRule.Create(buildApprovalRule(req, projectID, uuid.Nil))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": rule})
}

func (h *approvalRuleHandler) List(c *gin.Context) {
	projectID, ok := parseProjectPath(c)
	if !ok || !h.h.requireProjectAccess(c, projectID, "approval_rule", "read") {
		return
	}
	page := intQuery(c, "page", 1)
	pageSize := intQuery(c, "page_size", 20)
	rules, total, err := h.svc.ApprovalRule.List(projectID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{
		"items": rules, "total": total, "page": page, "page_size": pageSize,
	}})
}

func (h *approvalRuleHandler) GetByID(c *gin.Context) {
	rule, ok := h.loadRule(c, "approval_rule", "read")
	if !ok {
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": rule})
}

func (h *approvalRuleHandler) Update(c *gin.Context) {
	rule, ok := h.loadRule(c, "approval_rule", "update")
	if !ok {
		return
	}
	var req approvalRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updated, err := h.svc.ApprovalRule.Update(buildApprovalRule(req, rule.ProjectID, rule.ID))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": updated})
}

func (h *approvalRuleHandler) Delete(c *gin.Context) {
	rule, ok := h.loadRule(c, "approval_rule", "delete")
	if !ok {
		return
	}
	if err := h.svc.ApprovalRule.Delete(rule.ID); err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "approval rule deleted"})
}

func (h *approvalRuleHandler) loadRule(c *gin.Context, resource, action string) (*model.ApprovalRule, bool) {
	id, err := uuid.Parse(c.Param("rule_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid rule_id"})
		return nil, false
	}
	rule, err := h.svc.ApprovalRule.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "approval rule not found"})
		return nil, false
	}
	if !h.h.requireProjectAccess(c, rule.ProjectID, resource, action) {
		return nil, false
	}
	return rule, true
}

func buildApprovalRule(req approvalRuleRequest, projectID uuid.UUID, id uuid.UUID) *model.ApprovalRule {
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	if req.Environment == "" {
		req.Environment = "*"
	}
	if req.Priority == "" {
		req.Priority = "normal"
	}
	if req.TimeoutAction == "" {
		req.TimeoutAction = "hold"
	}
	rule := &model.ApprovalRule{
		Name: req.Name, Type: req.Type, Environment: req.Environment, Priority: req.Priority,
		Mode: req.Mode, TimeoutSeconds: req.TimeoutSeconds, TimeoutAction: req.TimeoutAction,
		Enabled: enabled, NotifyChannelIDs: make([]uuid.UUID, 0, len(req.NotifyChannelIDs)),
	}
	rule.ID = id
	rule.ProjectID = projectID
	for _, raw := range req.NotifyChannelIDs {
		if channelID, err := uuid.Parse(raw); err == nil {
			rule.NotifyChannelIDs = append(rule.NotifyChannelIDs, channelID)
		}
	}
	for _, step := range req.Steps {
		ruleStep := model.ApprovalRuleStep{Order: step.Order, RoleCode: step.RoleCode}
		if step.Required != nil {
			ruleStep.Required = *step.Required
		} else {
			ruleStep.Required = true
		}
		if step.ApproverID != "" {
			if approverID, err := uuid.Parse(step.ApproverID); err == nil {
				ruleStep.ApproverID = &approverID
			}
		}
		rule.Steps = append(rule.Steps, ruleStep)
	}
	return rule
}
