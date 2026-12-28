package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/service"
)

// AuthMiddleware 认证中间件
func AuthMiddleware(authService service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization header is required"})
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header format"})
			c.Abort()
			return
		}

		user, err := authService.GetUserFromToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			c.Abort()
			return
		}

		// 首次登录/重置密码后，强制修改密码之前仅允许访问 /me 与修改密码接口
		if user.NeedChangePassword && !isPasswordChangeAllowed(c) {
			c.JSON(http.StatusForbidden, gin.H{
				"code":  "PASSWORD_CHANGE_REQUIRED",
				"error": "password change required",
			})
			c.Abort()
			return
		}

		c.Set("userID", user.ID)
		c.Set("user", user)
		c.Next()
	}
}

func isPasswordChangeAllowed(c *gin.Context) bool {
	path := c.FullPath()
	if c.Request.Method == http.MethodGet && path == "/api/v1/me" {
		return true
	}
	if c.Request.Method == http.MethodPost && strings.HasPrefix(path, "/api/v1/users/") && strings.HasSuffix(path, "/change-password") {
		return true
	}
	return false
}

// HasPermission 判断用户是否拥有指定资源的操作权限
func HasPermission(user *model.User, resource, action string) bool {
	if user == nil {
		return false
	}
	for _, role := range user.Roles {
		if role.Code == "super_admin" {
			return true
		}
		for _, p := range role.Permissions {
			if p.Resource == "*" || (p.Resource == resource && p.Action == action) {
				return true
			}
		}
	}
	return false
}

// RequirePermission 权限校验中间件（需在 AuthMiddleware 之后使用）
func RequirePermission(resource, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			c.Abort()
			return
		}
		user, ok := raw.(*model.User)
		if !ok || !HasPermission(user, resource, action) {
			c.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
			c.Abort()
			return
		}
		c.Next()
	}
}
