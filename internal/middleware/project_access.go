package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/service"
	"gorm.io/gorm"
)

// RequireProjectAccess 根据路径 project_id 强制项目级归属校验
func RequireProjectAccess(svc *service.Service, resource, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if svc == nil || svc.Access == nil {
			return
		}
		projectID, err := uuid.Parse(c.Param("project_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project_id"})
			c.Abort()
			return
		}
		user := getUser(c)
		if err := svc.Access.EnsureProject(user, projectID, resource, action); err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "project access denied"})
			c.Abort()
			return
		}
	}
}

// RequireProjectOwner 根据已加载对象的 ProjectID 强制项目级归属校验
func RequireProjectOwner(svc *service.Service, resource, action string, lookup func(*gin.Context) (uuid.UUID, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		if svc == nil || svc.Access == nil {
			return
		}
		projectID, err := lookup(c)
		if err != nil {
			return
		}
		if err := svc.Access.EnsureProject(getUser(c), projectID, resource, action); err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "project access denied"})
			c.Abort()
			return
		}
	}
}

// RequireProjectAccessID 根据路径中的资源 ID 查询 project_id 并强制项目级归属校验
func RequireProjectAccessID(access service.AccessService, db *gorm.DB, table, param, resource, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if access == nil || db == nil {
			return
		}
		id, err := uuid.Parse(c.Param(param))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			c.Abort()
			return
		}
		// 注意：google/uuid.UUID 未实现 sql.Scanner，必须扫描为字符串再解析
		var projectIDStr string
		if err := db.Table(table).Select("project_id::text").Where("id = ? AND deleted_at IS NULL", id).Row().Scan(&projectIDStr); err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "resource not found"})
			c.Abort()
			return
		}
		projectID, err := uuid.Parse(projectIDStr)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "resource not found"})
			c.Abort()
			return
		}
		if err := access.EnsureProject(getUser(c), projectID, resource, action); err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "project access denied"})
			c.Abort()
			return
		}
	}
}

func getUser(c *gin.Context) *model.User {
	raw, exists := c.Get("user")
	if !exists {
		return nil
	}
	user, _ := raw.(*model.User)
	return user
}
