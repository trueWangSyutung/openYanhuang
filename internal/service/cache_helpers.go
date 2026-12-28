package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/cache"
	"github.com/yanhuang/yanhuang/internal/realtime"
	"github.com/yanhuang/yanhuang/internal/repository"
)

const configCacheTTL = 30 * time.Second

func groupsCacheKey(projectID uuid.UUID) string {
	return "yanhuang:config:groups:" + projectID.String()
}

func itemsCacheKey(groupID uuid.UUID) string {
	return "yanhuang:config:items:" + groupID.String()
}

func strategiesCacheKey(groupID uuid.UUID) string {
	return "yanhuang:config:strategies:" + groupID.String()
}

func experimentsCacheKey(groupID uuid.UUID) string {
	return "yanhuang:config:experiments:" + groupID.String()
}

func cacheGetJSON[T any](c *cache.Cache, key string) (T, bool) {
	var value T
	if c == nil || !c.Enabled() {
		return value, false
	}
	if !c.GetJSON(context.Background(), key, &value) {
		return value, false
	}
	return value, true
}

func cacheSetJSON(c *cache.Cache, key string, value interface{}) {
	if c == nil || !c.Enabled() {
		return
	}
	c.SetJSON(context.Background(), key, value, configCacheTTL)
}

func invalidateGroupConfig(c *cache.Cache, groupID uuid.UUID) {
	if c == nil || !c.Enabled() || groupID == uuid.Nil {
		return
	}
	c.Delete(context.Background(), itemsCacheKey(groupID), strategiesCacheKey(groupID), experimentsCacheKey(groupID))
}

func invalidateProjectCache(c *cache.Cache, projectID uuid.UUID, groupIDs ...uuid.UUID) {
	if c == nil || !c.Enabled() {
		return
	}
	keys := []string{groupsCacheKey(projectID)}
	for _, groupID := range groupIDs {
		keys = append(keys, itemsCacheKey(groupID), strategiesCacheKey(groupID), experimentsCacheKey(groupID))
	}
	c.Delete(context.Background(), keys...)
}

func notifyConfigChange(hub *realtime.Hub, projectID uuid.UUID, groupCode string, version int, changedKeys []string) {
	if hub == nil {
		return
	}
	hub.NotifyConfigChange(projectID, "", groupCode, version, changedKeys)
}

func notifyConfigMutation(repo *repository.Repository, c *cache.Cache, hub *realtime.Hub, projectID, groupID uuid.UUID, key string, version int) {
	invalidateGroupConfig(c, groupID)
	groupCode := ""
	if repo != nil {
		if group, err := repo.ConfigGroup.GetByID(groupID); err == nil {
			groupCode = group.Code
		}
	}
	var changedKeys []string
	if key != "" {
		changedKeys = []string{key}
	}
	notifyConfigChange(hub, projectID, groupCode, version, changedKeys)
}
