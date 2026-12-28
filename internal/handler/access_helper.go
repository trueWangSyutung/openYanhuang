package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/service"
)

func currentUserID(c *gin.Context) uuid.UUID {
	raw, exists := c.Get("userID")
	if !exists {
		return uuid.Nil
	}
	id, _ := raw.(uuid.UUID)
	return id
}

func currentUser(c *gin.Context) *model.User {
	raw, exists := c.Get("user")
	if !exists {
		return nil
	}
	user, _ := raw.(*model.User)
	return user
}

func (h *Handler) requireProjectAccess(c *gin.Context, projectID uuid.UUID, resource, action string) bool {
	if h == nil || h.svc == nil || h.svc.Access == nil {
		return true
	}
	if err := h.svc.Access.EnsureProject(currentUser(c), projectID, resource, action); err != nil {
		writeAccessError(c, err)
		return false
	}
	return true
}

func writeAccessError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": "project access denied"})
	case errors.Is(err, service.ErrUnauthorized):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
	case errors.Is(err, service.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
	case errors.Is(err, service.ErrInvalidParam):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "permission check failed"})
	}
}
