package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/service"
)

// ConfigHandler 配置获取处理器接口
type ConfigHandler interface {
	GetConfig(c *gin.Context)
	GetGroupConfig(c *gin.Context)
}

type configHandler struct {
	svc *service.Service
}

func NewConfigHandler(svc *service.Service) ConfigHandler {
	return &configHandler{svc: svc}
}

func (h *configHandler) GetConfig(c *gin.Context) {
	projectIDStr := c.Param("project_id")
	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project_id"})
		return
	}

	environment := c.Param("environment")
	if environment == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "environment is required"})
		return
	}

	// 获取App Key和包名
	appKey := c.Query("app_key")
	packageName := c.Query("package_name")

	// 构建设备信息
	deviceInfo := &service.DeviceInfo{
		DeviceID:     c.Query("device_id"),
		Manufacturer: c.Query("device_manufacturer"),
		Brand:        c.Query("device_brand"),
		Model:        c.Query("device_model"),
		OS:           c.Query("device_os"),
		OSVersion:    c.Query("device_os_version"),
		ROMVersion:   c.Query("device_rom_version"),
		AppVersion:   c.Query("app_version"),
		IP:           c.ClientIP(),
		PackageName:  packageName,
	}

	config, err := h.svc.Config.GetConfig(projectID, environment, deviceInfo, appKey)
	if err != nil {
		writeConfigError(c, err)
		return
	}
	if h.svc.Metrics != nil {
		h.svc.Metrics.ConfigRequests.WithLabelValues(projectID.String(), environment).Inc()
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": config,
	})
}

func (h *configHandler) GetGroupConfig(c *gin.Context) {
	projectIDStr := c.Param("project_id")
	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project_id"})
		return
	}

	groupCode := c.Param("group_code")
	if groupCode == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "group_code is required"})
		return
	}

	environment := c.Param("environment")
	if environment == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "environment is required"})
		return
	}

	// 获取App Key和包名
	appKey := c.Query("app_key")
	packageName := c.Query("package_name")

	// 构建设备信息
	deviceInfo := &service.DeviceInfo{
		DeviceID:     c.Query("device_id"),
		Manufacturer: c.Query("device_manufacturer"),
		Brand:        c.Query("device_brand"),
		Model:        c.Query("device_model"),
		OS:           c.Query("device_os"),
		OSVersion:    c.Query("device_os_version"),
		ROMVersion:   c.Query("device_rom_version"),
		AppVersion:   c.Query("app_version"),
		IP:           c.ClientIP(),
		PackageName:  packageName,
	}

	config, err := h.svc.Config.GetGroupConfig(projectID, groupCode, environment, deviceInfo, appKey)
	if err != nil {
		writeConfigError(c, err)
		return
	}
	if h.svc.Metrics != nil {
		h.svc.Metrics.ConfigRequests.WithLabelValues(projectID.String(), environment).Inc()
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": config,
	})
}

func writeConfigError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidApp):
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrInvalidParam):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get config"})
	}
}
