package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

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
	Search(c *gin.Context)
	Export(c *gin.Context)
	RetentionPolicy(c *gin.Context)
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

func (h *auditLogHandler) Search(c *gin.Context) {
	filter, ok := auditFilter(c)
	if !ok {
		return
	}
	logs, err := h.svc.AuditLog.Search(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"items": logs, "count": len(logs)}})
}

func (h *auditLogHandler) Export(c *gin.Context) {
	filter, ok := auditFilter(c)
	if !ok {
		return
	}
	result, err := h.svc.AuditLog.Export(c.Request.Context(), filter)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="`+result.Filename+`"`)
	c.Data(http.StatusOK, result.MIME, result.Content)
}

func (h *auditLogHandler) RetentionPolicy(c *gin.Context) {
	retentionDays, maxRows := h.svc.AuditLog.Configuration()
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{
		"retention_days":  retentionDays,
		"max_export_rows": maxRows,
	}})
}

func auditFilter(c *gin.Context) (service.AuditLogFilter, bool) {
	var filter service.AuditLogFilter
	if raw := c.Query("start_time"); raw != "" {
		value, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start_time"})
			return filter, false
		}
		filter.StartTime = value
	}
	if raw := c.Query("end_time"); raw != "" {
		value, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end_time"})
			return filter, false
		}
		filter.EndTime = value
	}
	if raw := c.Query("actor_id"); raw != "" {
		value, err := uuid.Parse(raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid actor_id"})
			return filter, false
		}
		filter.ActorID = &value
	}
	if raw := c.Query("resource_id"); raw != "" {
		value, err := uuid.Parse(raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid resource_id"})
			return filter, false
		}
		filter.ResourceID = &value
	}
	filter.Action = c.Query("action")
	filter.ResourceType = c.Query("resource_type")
	filter.Limit = intQuery(c, "limit", 10000)
	return filter, true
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
