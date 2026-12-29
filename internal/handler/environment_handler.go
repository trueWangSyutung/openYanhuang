package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/service"
)

// EnvironmentHandler 环境管理处理器接口
type EnvironmentHandler interface {
	Create(c *gin.Context)
	List(c *gin.Context)
	GetByID(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
	Sync(c *gin.Context)
	PreviewSync(c *gin.Context)
	ListSyncRecords(c *gin.Context)
	RollbackSync(c *gin.Context)
}

type environmentHandler struct {
	h   *Handler
	svc *service.Service
}

func NewEnvironmentHandler(h *Handler) EnvironmentHandler {
	return &environmentHandler{h: h, svc: h.svc}
}

type environmentRequest struct {
	Name        string `json:"name" binding:"required"`
	Code        string `json:"code" binding:"required"`
	Description string `json:"description"`
	Sort        int    `json:"sort"`
	Status      string `json:"status"`
	IsDefault   bool   `json:"is_default"`
}

type environmentSyncRequest struct {
	SourceEnvironment string   `json:"source_environment" binding:"required"`
	TargetEnvironment string   `json:"target_environment" binding:"required"`
	ConfigItemIDs     []string `json:"config_item_ids"`
	Force             bool     `json:"force"`
}

type environmentSyncPreviewRequest struct {
	SourceEnvironment string   `json:"source_environment" binding:"required"`
	TargetEnvironment string   `json:"target_environment" binding:"required"`
	ConfigItemIDs     []string `json:"config_item_ids"`
}

func (h *environmentHandler) Create(c *gin.Context) {
	projectID, ok := parseProjectPath(c)
	if !ok || !h.h.requireProjectAccess(c, projectID, "environment", "create") {
		return
	}
	var req environmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	environment, err := h.svc.Environment.Create(&model.Environment{
		ProjectID:   projectID,
		Name:        req.Name,
		Code:        req.Code,
		Description: req.Description,
		Sort:        req.Sort,
		Status:      req.Status,
		IsDefault:   req.IsDefault,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": environment})
}

func (h *environmentHandler) List(c *gin.Context) {
	projectID, ok := parseProjectPath(c)
	if !ok || !h.h.requireProjectAccess(c, projectID, "environment", "read") {
		return
	}
	page := intQuery(c, "page", 1)
	pageSize := intQuery(c, "page_size", 20)
	environments, total, err := h.svc.Environment.ListByProject(projectID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{
		"items": environments, "total": total, "page": page, "page_size": pageSize,
	}})
}

func (h *environmentHandler) GetByID(c *gin.Context) {
	environment, ok := h.loadEnvironment(c, "environment", "read")
	if !ok {
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": environment})
}

func (h *environmentHandler) Update(c *gin.Context) {
	environment, ok := h.loadEnvironment(c, "environment", "update")
	if !ok {
		return
	}
	var req environmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updated, err := h.svc.Environment.Update(environment.ID, req.Name, req.Code, req.Description, req.Sort, req.Status)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": updated})
}

func (h *environmentHandler) Delete(c *gin.Context) {
	environment, ok := h.loadEnvironment(c, "environment", "delete")
	if !ok {
		return
	}
	if err := h.svc.Environment.Delete(environment.ID); err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "environment deleted"})
}

func (h *environmentHandler) Sync(c *gin.Context) {
	projectID, ok := parseProjectPath(c)
	if !ok || !h.h.requireProjectAccess(c, projectID, "environment", "sync") {
		return
	}
	var req environmentSyncRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ids, ok := parseUUIDList(c, req.ConfigItemIDs)
	if !ok {
		return
	}
	userID := currentUserID(c)
	result, err := h.svc.Environment.SyncWithOptions(projectID, req.SourceEnvironment, req.TargetEnvironment, ids, userID, req.Force)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

func (h *environmentHandler) PreviewSync(c *gin.Context) {
	projectID, ok := parseProjectPath(c)
	if !ok || !h.h.requireProjectAccess(c, projectID, "environment", "read") {
		return
	}
	var req environmentSyncPreviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ids, ok := parseUUIDList(c, req.ConfigItemIDs)
	if !ok {
		return
	}
	plan, err := h.svc.Environment.PreviewSync(projectID, req.SourceEnvironment, req.TargetEnvironment, ids)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": plan})
}

func (h *environmentHandler) ListSyncRecords(c *gin.Context) {
	projectID, ok := parseProjectPath(c)
	if !ok || !h.h.requireProjectAccess(c, projectID, "environment", "read") {
		return
	}
	page := intQuery(c, "page", 1)
	pageSize := intQuery(c, "page_size", 20)
	records, total, err := h.svc.Environment.ListSyncRecords(projectID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"items": records, "total": total, "page": page, "page_size": pageSize}})
}

func (h *environmentHandler) RollbackSync(c *gin.Context) {
	syncID, err := uuid.Parse(c.Param("sync_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid sync_id"})
		return
	}
	record, err := h.svc.Environment.GetSyncRecord(syncID)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	if !h.h.requireProjectAccess(c, record.ProjectID, "environment", "sync") {
		return
	}
	result, err := h.svc.Environment.RollbackSync(syncID, currentUserID(c))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

func parseUUIDList(c *gin.Context, values []string) ([]uuid.UUID, bool) {
	ids := make([]uuid.UUID, 0, len(values))
	for _, raw := range values {
		id, err := uuid.Parse(raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid config_item_ids"})
			return nil, false
		}
		ids = append(ids, id)
	}
	return ids, true
}

func (h *environmentHandler) loadEnvironment(c *gin.Context, resource, action string) (*model.Environment, bool) {
	id, err := uuid.Parse(c.Param("environment_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid environment_id"})
		return nil, false
	}
	environment, err := h.svc.Environment.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "environment not found"})
		return nil, false
	}
	if !h.h.requireProjectAccess(c, environment.ProjectID, resource, action) {
		return nil, false
	}
	return environment, true
}

func parseProjectPath(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("project_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project_id"})
		return uuid.Nil, false
	}
	return id, true
}

func writeServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrInvalidParam), errors.Is(err, service.ErrInvalidStatus),
		errors.Is(err, service.ErrCodeAlreadyExists), errors.Is(err, service.ErrKeyAlreadyExists):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrConflict):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
}
