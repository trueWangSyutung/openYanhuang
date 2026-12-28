package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/service"
	"gorm.io/gorm"
)

// AuditLogHandler 审计日志处理器接口
type AuditLogHandler interface {
	List(c *gin.Context)
	GetByID(c *gin.Context)
}

type auditLogHandler struct {
	svc *service.Service
}

func NewAuditLogHandler(svc *service.Service) AuditLogHandler {
	return &auditLogHandler{svc: svc}
}

func (h *auditLogHandler) List(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}
	pageSize, err := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	var (
		logs  []model.AuditLog
		total int64
		err2  error
	)
	if actorRaw := c.Query("actor_id"); actorRaw != "" {
		actorID, err := uuid.Parse(actorRaw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid actor_id"})
			return
		}
		logs, total, err2 = h.svc.AuditLog.ListByActor(actorID, page, pageSize)
	} else if resourceType := c.Query("resource_type"); resourceType != "" {
		resourceIDRaw := c.Query("resource_id")
		if resourceIDRaw == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "resource_id is required with resource_type"})
			return
		}
		resourceID, err := uuid.Parse(resourceIDRaw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid resource_id"})
			return
		}
		logs, total, err2 = h.svc.AuditLog.ListByResource(resourceType, resourceID, page, pageSize)
	} else {
		logs, total, err2 = h.svc.AuditLog.List(page, pageSize)
	}
	if err2 != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err2.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"items":     logs,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

func (h *auditLogHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	entry, err := h.svc.AuditLog.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "audit log not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": entry})
}
