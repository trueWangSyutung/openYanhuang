package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/service"
)

// ApprovalHandler 审批处理器接口
type ApprovalHandler interface {
	CreateTicket(c *gin.Context)
	GetTicketByID(c *gin.Context)
	FieldDiff(c *gin.Context)
	ListTicketsByProject(c *gin.Context)
	ListMyTickets(c *gin.Context)
	ListPendingTickets(c *gin.Context)
	Approve(c *gin.Context)
	Reject(c *gin.Context)
	Comment(c *gin.Context)
	Cancel(c *gin.Context)
}

type approvalHandler struct {
	svc *service.Service
}

func NewApprovalHandler(svc *service.Service) ApprovalHandler {
	return &approvalHandler{svc: svc}
}

type CreateApprovalTicketRequest struct {
	ProjectID      string                 `json:"project_id" binding:"required"`
	Type           string                 `json:"type" binding:"required"`
	TargetID       string                 `json:"target_id" binding:"required"`
	TargetSnapshot map[string]interface{} `json:"target_snapshot" binding:"required"`
	ChangeDiff     map[string]interface{} `json:"change_diff"`
	Environment    string                 `json:"environment" binding:"required"`
	Priority       string                 `json:"priority"`
	SubmitReason   string                 `json:"submit_reason"`
}

type ApprovalActionRequest struct {
	Comment string `json:"comment"`
}

func (h *approvalHandler) CreateTicket(c *gin.Context) {
	var req CreateApprovalTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	projectID, err := uuid.Parse(req.ProjectID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project_id"})
		return
	}

	targetID, err := uuid.Parse(req.TargetID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid target_id"})
		return
	}
	if h.svc.Access != nil {
		if err := h.svc.Access.EnsureProject(currentUser(c), projectID, "approval", "create"); err != nil {
			writeAccessError(c, err)
			return
		}
	}

	// 从上下文获取用户ID
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	ticket := &model.ApprovalTicket{
		ProjectID:      projectID,
		Type:           req.Type,
		TargetID:       targetID,
		TargetSnapshot: model.JSON(req.TargetSnapshot),
		ChangeDiff:     model.JSON(req.ChangeDiff),
		Environment:    req.Environment,
		Priority:       req.Priority,
		SubmitterID:    userID.(uuid.UUID),
		SubmitReason:   req.SubmitReason,
	}

	created, err := h.svc.Approval.CreateTicket(ticket)
	if err != nil {
		writeApprovalError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": created,
	})
}

func (h *approvalHandler) GetTicketByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	ticket, err := h.svc.Approval.GetTicketByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "approval ticket not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": ticket,
	})
}

func (h *approvalHandler) FieldDiff(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if _, err := h.svc.Approval.GetTicketByID(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "approval ticket not found"})
		return
	}
	diffs, err := h.svc.Approval.FieldDiff(id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"items": diffs, "count": len(diffs)}})
}

func (h *approvalHandler) ListTicketsByProject(c *gin.Context) {
	projectIDStr := c.Param("project_id")
	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project_id"})
		return
	}

	status := c.Query("status")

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

	tickets, total, err := h.svc.Approval.ListTicketsByProject(projectID, status, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"items":     tickets,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

func (h *approvalHandler) ListMyTickets(c *gin.Context) {
	// 从上下文获取用户ID
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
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

	tickets, total, err := h.svc.Approval.ListTicketsBySubmitter(userID.(uuid.UUID), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"items":     tickets,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

func (h *approvalHandler) ListPendingTickets(c *gin.Context) {
	// 从上下文获取用户ID
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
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

	tickets, total, err := h.svc.Approval.ListTicketsByApprover(userID.(uuid.UUID), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"items":     tickets,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

func (h *approvalHandler) Approve(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req ApprovalActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 从上下文获取用户ID
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	if err := h.svc.Approval.Approve(id, userID.(uuid.UUID), req.Comment); err != nil {
		writeApprovalError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "approval ticket approved",
	})
}

func (h *approvalHandler) Reject(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req ApprovalActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 从上下文获取用户ID
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	if err := h.svc.Approval.Reject(id, userID.(uuid.UUID), req.Comment); err != nil {
		writeApprovalError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "approval ticket rejected",
	})
}

func (h *approvalHandler) Comment(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req ApprovalActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 从上下文获取用户ID
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	if err := h.svc.Approval.Comment(id, userID.(uuid.UUID), req.Comment); err != nil {
		writeApprovalError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "comment added",
	})
}

func (h *approvalHandler) Cancel(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	// 从上下文获取用户ID
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	if err := h.svc.Approval.Cancel(id, userID.(uuid.UUID)); err != nil {
		writeApprovalError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "approval ticket cancelled",
	})
}

func writeApprovalError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrForbidden), errors.Is(err, service.ErrUnauthorized):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrInvalidStatus), errors.Is(err, service.ErrInvalidParam):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "approval operation failed"})
	}
}
