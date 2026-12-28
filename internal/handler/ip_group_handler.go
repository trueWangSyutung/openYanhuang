package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/service"
)

// IPGroupHandler IP 地址组处理器接口
type IPGroupHandler interface {
	Create(c *gin.Context)
	List(c *gin.Context)
	GetByID(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
}

type ipGroupHandler struct {
	h   *Handler
	svc *service.Service
}

func NewIPGroupHandler(h *Handler) IPGroupHandler {
	return &ipGroupHandler{h: h, svc: h.svc}
}

type ipGroupRequest struct {
	Name        string   `json:"name" binding:"required"`
	Code        string   `json:"code" binding:"required"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Status      string   `json:"status"`
	Addresses   []struct {
		CIDR    string `json:"cidr" binding:"required"`
		Comment string `json:"comment"`
	} `json:"addresses"`
}

func (h *ipGroupHandler) Create(c *gin.Context) {
	projectID, ok := parseProjectPath(c)
	if !ok || !h.h.requireProjectAccess(c, projectID, "ip_group", "create") {
		return
	}
	var req ipGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	group, err := h.svc.IPGroup.Create(buildIPGroup(req, projectID, uuid.Nil))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": group})
}

func (h *ipGroupHandler) List(c *gin.Context) {
	projectID, ok := parseProjectPath(c)
	if !ok || !h.h.requireProjectAccess(c, projectID, "ip_group", "read") {
		return
	}
	page := intQuery(c, "page", 1)
	pageSize := intQuery(c, "page_size", 20)
	groups, total, err := h.svc.IPGroup.List(projectID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{
		"items": groups, "total": total, "page": page, "page_size": pageSize,
	}})
}

func (h *ipGroupHandler) GetByID(c *gin.Context) {
	group, ok := h.loadIPGroup(c, "ip_group", "read")
	if !ok {
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": group})
}

func (h *ipGroupHandler) Update(c *gin.Context) {
	group, ok := h.loadIPGroup(c, "ip_group", "update")
	if !ok {
		return
	}
	var req ipGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updated, err := h.svc.IPGroup.Update(buildIPGroup(req, group.ProjectID, group.ID))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": updated})
}

func (h *ipGroupHandler) Delete(c *gin.Context) {
	group, ok := h.loadIPGroup(c, "ip_group", "delete")
	if !ok {
		return
	}
	if err := h.svc.IPGroup.Delete(group.ID); err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ip group deleted"})
}

func (h *ipGroupHandler) loadIPGroup(c *gin.Context, resource, action string) (*model.IPGroup, bool) {
	id, err := uuid.Parse(c.Param("group_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid group_id"})
		return nil, false
	}
	group, err := h.svc.IPGroup.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ip group not found"})
		return nil, false
	}
	if !h.h.requireProjectAccess(c, group.ProjectID, resource, action) {
		return nil, false
	}
	return group, true
}

func buildIPGroup(req ipGroupRequest, projectID uuid.UUID, id uuid.UUID) *model.IPGroup {
	group := &model.IPGroup{
		Name:        req.Name,
		Code:        req.Code,
		Description: req.Description,
		Tags:        req.Tags,
		Status:      req.Status,
		Addresses:   make([]model.IPAddress, 0, len(req.Addresses)),
	}
	group.ID = id
	group.ProjectID = projectID
	for _, address := range req.Addresses {
		group.Addresses = append(group.Addresses, model.IPAddress{CIDR: address.CIDR, Comment: address.Comment})
	}
	return group
}
