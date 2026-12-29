package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/service"
)

type DashboardHandler interface {
	Summary(c *gin.Context)
	Activity(c *gin.Context)
}

type dashboardHandler struct {
	svc *service.Service
}

func NewDashboardHandler(svc *service.Service) DashboardHandler {
	return &dashboardHandler{svc: svc}
}

func (h *dashboardHandler) Summary(c *gin.Context) {
	projects, projectTotal, err := h.svc.Project.List(1, 20)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var pending int64
	if userID, ok := c.Get("userID"); ok {
		if uid, ok := userID.(uuid.UUID); ok {
			_, pending, _ = h.svc.Approval.ListTicketsByApprover(uid, 1, 1)
		}
	}
	running, _ := h.svc.Experiment.CountRunning()

	var devices service.DeviceStats
	for _, project := range projects {
		stats, err := h.svc.Device.Stats(c.Request.Context(), service.DeviceStatsFilters{ProjectID: project.ID})
		if err != nil {
			continue
		}
		devices.TotalRegistered += stats.TotalRegistered
		devices.OnlineDevices += stats.OnlineDevices
		devices.Active1d += stats.Active1d
		devices.Active7d += stats.Active7d
		devices.Active30d += stats.Active30d
		devices.NewDevices7d += stats.NewDevices7d
		devices.Events24h += stats.Events24h
	}
	if devices.TotalRegistered > 0 {
		devices.SurvivalRate = float64(devices.OnlineDevices) * 100 / float64(devices.TotalRegistered)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{
		"projects":             projectTotal,
		"pending_approvals":    pending,
		"running_experiments":  running,
		"device_total":         devices.TotalRegistered,
		"device_online":        devices.OnlineDevices,
		"device_survival_rate": devices.SurvivalRate,
		"device_active_1d":     devices.Active1d,
		"device_active_7d":     devices.Active7d,
		"device_new_7d":        devices.NewDevices7d,
		"events_24h":           devices.Events24h,
		"generated_at":         time.Now().UTC(),
	}})
}

func (h *dashboardHandler) Activity(c *gin.Context) {
	limit := intQuery(c, "limit", 20)
	if limit < 1 || limit > 50 {
		limit = 20
	}
	approvals := []interface{}{}
	if userID, ok := c.Get("userID"); ok {
		if uid, ok := userID.(uuid.UUID); ok {
			items, _, err := h.svc.Approval.ListTicketsByApprover(uid, 1, limit)
			if err == nil {
				for _, item := range items {
					approvals = append(approvals, gin.H{
						"id": item.ID, "type": item.Type, "status": item.Status,
						"project_id": item.ProjectID, "created_at": item.CreatedAt,
						"reason": item.SubmitReason,
					})
				}
			}
		}
	}
	auditItems, _, err := h.svc.AuditLog.List(1, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	activities := make([]gin.H, 0, len(auditItems))
	for _, entry := range auditItems {
		activities = append(activities, gin.H{
			"id": entry.ID, "actor_id": entry.ActorID, "action": entry.Action,
			"resource_type": entry.ResourceType, "resource_id": entry.ResourceID,
			"created_at": entry.CreatedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{
		"approvals": approvals, "activities": activities,
	}})
}
