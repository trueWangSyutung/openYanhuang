package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/service"
)

// NotificationHandler 通知渠道处理器接口
type NotificationHandler interface {
	Create(c *gin.Context)
	List(c *gin.Context)
	GetByID(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
	Test(c *gin.Context)
}

type notificationHandler struct {
	h   *Handler
	svc *service.Service
}

func NewNotificationHandler(h *Handler) NotificationHandler {
	return &notificationHandler{h: h, svc: h.svc}
}

type notificationRequest struct {
	Name    string                 `json:"name" binding:"required"`
	Type    string                 `json:"type" binding:"required"`
	Enabled *bool                  `json:"enabled"`
	Config  map[string]interface{} `json:"config"`
}

func (h *notificationHandler) Create(c *gin.Context) {
	projectID, ok := parseProjectPath(c)
	if !ok || !h.h.requireProjectAccess(c, projectID, "notification", "create") {
		return
	}
	var req notificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	channel, err := h.svc.Notification.Create(&model.NotificationChannel{
		ProjectID: projectID, Name: req.Name, Type: req.Type, Enabled: enabled,
	}, req.Config)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": channel})
}

func (h *notificationHandler) List(c *gin.Context) {
	projectID, ok := parseProjectPath(c)
	if !ok || !h.h.requireProjectAccess(c, projectID, "notification", "read") {
		return
	}
	page := intQuery(c, "page", 1)
	pageSize := intQuery(c, "page_size", 20)
	channels, total, err := h.svc.Notification.List(projectID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{
		"items": channels, "total": total, "page": page, "page_size": pageSize,
	}})
}

func (h *notificationHandler) GetByID(c *gin.Context) {
	channel, ok := h.loadChannel(c, "notification", "read")
	if !ok {
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": channel})
}

func (h *notificationHandler) Update(c *gin.Context) {
	channel, ok := h.loadChannel(c, "notification", "update")
	if !ok {
		return
	}
	var req notificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	enabled := channel.Enabled
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	updated, err := h.svc.Notification.Update(&model.NotificationChannel{
		BaseModel: channel.BaseModel, ProjectID: channel.ProjectID, Name: req.Name,
		Type: req.Type, Enabled: enabled,
	}, req.Config)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": updated})
}

func (h *notificationHandler) Delete(c *gin.Context) {
	channel, ok := h.loadChannel(c, "notification", "delete")
	if !ok {
		return
	}
	if err := h.svc.Notification.Delete(channel.ID); err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "notification channel deleted"})
}

func (h *notificationHandler) Test(c *gin.Context) {
	channel, ok := h.loadChannel(c, "notification", "test")
	if !ok {
		return
	}
	if err := h.svc.Notification.Test(channel.ID); err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "notification sent"})
}

func (h *notificationHandler) loadChannel(c *gin.Context, resource, action string) (*model.NotificationChannel, bool) {
	id, err := uuid.Parse(c.Param("channel_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid channel_id"})
		return nil, false
	}
	channel, err := h.svc.Notification.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "notification channel not found"})
		return nil, false
	}
	if !h.h.requireProjectAccess(c, channel.ProjectID, resource, action) {
		return nil, false
	}
	return channel, true
}
