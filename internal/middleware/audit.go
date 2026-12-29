package middleware

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/service"
)

var resourceTypeBySegment = map[string]string{
	"projects":           "project",
	"config-groups":      "config_group",
	"config-items":       "config_item",
	"release-strategies": "release_strategy",
	"experiments":        "experiment",
	"approvals":          "approval",
	"users":              "user",
	"apps":               "app",
	"ai-models":          "ai_model",
}

// AuditLog 记录已认证用户成功的写操作；需放在 AuthMiddleware 之后。
func AuditLog(svc *service.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		method := c.Request.Method
		if method != http.MethodPost && method != http.MethodPut && method != http.MethodPatch && method != http.MethodDelete {
			return
		}
		if c.Writer.Status() < 200 || c.Writer.Status() >= 300 {
			return
		}
		raw, ok := c.Get("user")
		user, valid := raw.(*model.User)
		if !ok || !valid || user == nil {
			return
		}

		resourceType, resourceID := auditResource(c)
		if resourceType == "" {
			return
		}

		entry := &model.AuditLog{
			ActorID:      user.ID,
			Action:       auditAction(c, method),
			ResourceType: resourceType,
			ResourceID:   resourceID,
			IPAddress:    c.ClientIP(),
			UserAgent:    c.Request.UserAgent(),
		}
		if err := svc.AuditLog.Create(entry); err != nil {
			slog.Warn("audit_log_write_failed", "request_id", c.GetString("requestID"), "error", err)
		}
	}
}

func auditResource(c *gin.Context) (string, uuid.UUID) {
	path := strings.TrimPrefix(c.FullPath(), "/api/v1/")
	segment := strings.SplitN(path, "/", 2)[0]
	resourceType := resourceTypeBySegment[segment]
	if resourceType == "" {
		return "", uuid.Nil
	}

	for _, param := range []string{"id", "project_id", "group_id"} {
		if v := c.Param(param); v != "" {
			if id, err := uuid.Parse(v); err == nil {
				return resourceType, id
			}
		}
	}
	return resourceType, uuid.Nil
}

func auditAction(c *gin.Context, method string) string {
	path := c.Request.URL.Path
	suffixActions := []struct {
		suffix string
		action string
	}{
		{"/approve", "approve"},
		{"/reject", "reject"},
		{"/cancel", "cancel"},
		{"/comment", "comment"},
		{"/rollback", "rollback"},
		{"/start", "start"},
		{"/pause", "pause"},
		{"/resume", "resume"},
		{"/terminate", "terminate"},
		{"/conclude", "conclude"},
		{"/reset-password", "reset_password"},
		{"/change-password", "change_password"},
		{"/regenerate-key", "regenerate_key"},
		{"/status", "update_status"},
	}
	for _, item := range suffixActions {
		if strings.HasSuffix(path, item.suffix) {
			return item.action
		}
	}
	if strings.HasSuffix(path, "/roles") || strings.Contains(path, "/roles/") {
		if method == http.MethodDelete {
			return "remove_role"
		}
		return "add_role"
	}
	switch method {
	case http.MethodPost:
		return "create"
	case http.MethodPut, http.MethodPatch:
		return "update"
	case http.MethodDelete:
		return "delete"
	default:
		return strings.ToLower(method)
	}
}
