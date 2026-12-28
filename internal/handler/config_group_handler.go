package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/service"
)

// ConfigGroupHandler 配置组合处理器接口
type ConfigGroupHandler interface {
	Create(c *gin.Context)
	GetByID(c *gin.Context)
	ListByProject(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
}

type configGroupHandler struct {
	svc *service.Service
}

func NewConfigGroupHandler(svc *service.Service) ConfigGroupHandler {
	return &configGroupHandler{svc: svc}
}

type CreateConfigGroupRequest struct {
	ProjectID   string   `json:"project_id"`
	Name        string   `json:"name" binding:"required"`
	Code        string   `json:"code" binding:"required"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	OwnerIDs    []string `json:"owner_ids"`
}

type UpdateConfigGroupRequest struct {
	Name        string   `json:"name" binding:"required"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	OwnerIDs    []string `json:"owner_ids"`
}

func (h *configGroupHandler) Create(c *gin.Context) {
	var req CreateConfigGroupRequest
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

	ownerIDs := make([]uuid.UUID, 0, len(req.OwnerIDs))
	for _, idStr := range req.OwnerIDs {
		id, err := uuid.Parse(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid owner_id"})
			return
		}
		ownerIDs = append(ownerIDs, id)
	}

	group, err := h.svc.ConfigGroup.Create(projectID, req.Name, req.Code, req.Description, req.Tags, ownerIDs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": group,
	})
}

func (h *configGroupHandler) GetByID(c *gin.Context) {
	idStr := c.Param("group_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	group, err := h.svc.ConfigGroup.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "config group not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": group,
	})
}

func (h *configGroupHandler) ListByProject(c *gin.Context) {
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

	groups, total, err := h.svc.ConfigGroup.ListByProject(projectID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"items":     groups,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

func (h *configGroupHandler) Update(c *gin.Context) {
	idStr := c.Param("group_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req UpdateConfigGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ownerIDs := make([]uuid.UUID, 0, len(req.OwnerIDs))
	for _, idStr := range req.OwnerIDs {
		ownerID, err := uuid.Parse(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid owner_id"})
			return
		}
		ownerIDs = append(ownerIDs, ownerID)
	}

	group, err := h.svc.ConfigGroup.Update(id, req.Name, req.Description, req.Tags, ownerIDs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": group,
	})
}

func (h *configGroupHandler) Delete(c *gin.Context) {
	idStr := c.Param("group_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.svc.ConfigGroup.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "config group deleted",
	})
}
