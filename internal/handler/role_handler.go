package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/service"
)

// RoleHandler 角色与权限管理处理器接口
type RoleHandler interface {
	ListPermissions(c *gin.Context)
	ListRoles(c *gin.Context)
	CreateRole(c *gin.Context)
	UpdateRole(c *gin.Context)
	DeleteRole(c *gin.Context)
	AssignUserRoles(c *gin.Context)
}

type roleHandler struct {
	svc *service.Service
}

func NewRoleHandler(svc *service.Service) RoleHandler {
	return &roleHandler{svc: svc}
}

type createRoleRequest struct {
	Name        string   `json:"name" binding:"required"`
	Code        string   `json:"code" binding:"required"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions" binding:"required"`
}

type updateRoleRequest struct {
	Name        string   `json:"name" binding:"required"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions" binding:"required"`
}

type assignmentRequest struct {
	RoleID    string `json:"role_id" binding:"required"`
	ProjectID string `json:"project_id"`
}

type assignUserRolesRequest struct {
	Assignments []assignmentRequest `json:"assignments"`
}

func (h *roleHandler) ListPermissions(c *gin.Context) {
	page := intQuery(c, "page", 1)
	pageSize := intQuery(c, "page_size", 500)
	permissions, total, err := h.svc.Role.ListPermissions(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{
		"items": permissions, "total": total, "page": page, "page_size": pageSize,
	}})
}

func (h *roleHandler) ListRoles(c *gin.Context) {
	page := intQuery(c, "page", 1)
	pageSize := intQuery(c, "page_size", 100)
	roles, total, err := h.svc.Role.ListRoles(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{
		"items": roles, "total": total, "page": page, "page_size": pageSize,
	}})
}

func (h *roleHandler) CreateRole(c *gin.Context) {
	var req createRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	role, err := h.svc.Role.CreateRole(currentUser(c), req.Name, req.Code, req.Description, req.Permissions)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": role})
}

func (h *roleHandler) UpdateRole(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req updateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	role, err := h.svc.Role.UpdateRole(currentUser(c), id, req.Name, req.Description, req.Permissions)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": role})
}

func (h *roleHandler) DeleteRole(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.Role.DeleteRole(currentUser(c), id); err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "role deleted"})
}

func (h *roleHandler) AssignUserRoles(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req assignUserRolesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	assignments := make([]service.UserRoleAssignment, 0, len(req.Assignments))
	for _, raw := range req.Assignments {
		roleID, err := uuid.Parse(raw.RoleID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid role_id"})
			return
		}
		assignment := service.UserRoleAssignment{RoleID: roleID}
		if raw.ProjectID != "" {
			projectID, err := uuid.Parse(raw.ProjectID)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project_id"})
				return
			}
			assignment.ProjectID = &projectID
		}
		assignments = append(assignments, assignment)
	}
	user, err := h.svc.Role.AssignUserRoles(currentUser(c), userID, assignments)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": user})
}
