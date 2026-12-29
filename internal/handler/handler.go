package handler

import (
	"github.com/yanhuang/yanhuang/internal/realtime"
	"github.com/yanhuang/yanhuang/internal/service"
)

// Handler 处理器集合
type Handler struct {
	svc *service.Service

	// 各领域处理器
	Project          ProjectHandler
	ConfigGroup      ConfigGroupHandler
	ConfigItem       ConfigItemHandler
	ReleaseStrategy  ReleaseStrategyHandler
	Experiment       ExperimentHandler
	Approval         ApprovalHandler
	User             UserHandler
	Auth             AuthHandler
	Config           ConfigHandler
	Dashboard        DashboardHandler
	WebSocket        WebSocketHandler
	App              AppHandler
	AuditLog         AuditLogHandler
	Device           DeviceHandler
	Environment      EnvironmentHandler
	IPGroup          IPGroupHandler
	Notification     NotificationHandler
	ApprovalRule     ApprovalRuleHandler
	ApprovalTemplate ApprovalTemplateHandler
	ExperimentMetric ExperimentMetricHandler
	Role             RoleHandler
	Analytics        AnalyticsHandler
	AI               AIHandler
}

// New 创建处理器实例
func New(svc *service.Service, hub *realtime.Hub) *Handler {
	h := &Handler{
		svc: svc,
	}

	h.Project = NewProjectHandler(svc)
	h.ConfigGroup = NewConfigGroupHandler(svc)
	h.ConfigItem = NewConfigItemHandler(svc)
	h.ReleaseStrategy = NewReleaseStrategyHandler(svc)
	h.Experiment = NewExperimentHandler(svc)
	h.Approval = NewApprovalHandler(svc)
	h.User = NewUserHandler(svc)
	h.Auth = NewAuthHandler(svc)
	h.Config = NewConfigHandler(svc)
	h.Dashboard = NewDashboardHandler(svc)
	h.WebSocket = NewWebSocketHandler(svc, hub)
	h.App = NewAppHandler(svc)
	h.AuditLog = NewAuditLogHandler(svc)
	h.Device = NewDeviceHandler(svc)
	h.Environment = NewEnvironmentHandler(h)
	h.IPGroup = NewIPGroupHandler(h)
	h.Notification = NewNotificationHandler(h)
	h.ApprovalRule = NewApprovalRuleHandler(h)
	h.ApprovalTemplate = NewApprovalTemplateHandler(h)
	h.ExperimentMetric = NewExperimentMetricHandler(h)
	h.Role = NewRoleHandler(svc)
	h.Analytics = NewAnalyticsHandler(svc)
	h.AI = NewAIHandler(h)

	return h
}
