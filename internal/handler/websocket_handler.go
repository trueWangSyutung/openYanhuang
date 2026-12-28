package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/middleware"
	"github.com/yanhuang/yanhuang/internal/realtime"
	"github.com/yanhuang/yanhuang/internal/service"
)

// WebSocketHandler WebSocket处理器接口
type WebSocketHandler interface {
	HandleWebSocket(c *gin.Context)
}

type webSocketHandler struct {
	svc *service.Service
	hub *realtime.Hub
}

func NewWebSocketHandler(svc *service.Service, hub *realtime.Hub) WebSocketHandler {
	return &webSocketHandler{svc: svc, hub: hub}
}

func (h *webSocketHandler) HandleWebSocket(c *gin.Context) {
	projectID, err := uuid.Parse(c.Param("project_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project_id"})
		return
	}
	environment := c.Param("environment")
	if environment == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "environment is required"})
		return
	}

	token := c.Query("token")
	if token == "" {
		authHeader := c.GetHeader("Authorization")
		if parts := strings.SplitN(authHeader, " ", 2); len(parts) == 2 && parts[0] == "Bearer" {
			token = parts[1]
		}
	}
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "token is required"})
		return
	}

	user, err := h.svc.Auth.GetUserFromToken(token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
		return
	}
	if user.NeedChangePassword {
		c.JSON(http.StatusForbidden, gin.H{
			"code":  "PASSWORD_CHANGE_REQUIRED",
			"error": "password change required",
		})
		return
	}
	if !middleware.HasPermission(user, "config_item", "read") && !middleware.HasPermission(user, "project", "read") {
		c.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
		return
	}
	if _, err := h.svc.Project.GetByID(projectID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	if h.svc.Access != nil {
		if err := h.svc.Access.EnsureProject(user, projectID, "config_item", "read"); err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "project access denied"})
			return
		}
	}
	if h.hub == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "websocket service unavailable"})
		return
	}

	if h.svc.Metrics != nil {
		h.svc.Metrics.WebSocketClients.Inc()
		defer h.svc.Metrics.WebSocketClients.Dec()
	}
	_ = h.hub.Serve(c, projectID, environment)
}
