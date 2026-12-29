package service

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/repository"
	"gorm.io/gorm"
)

type permissionDef struct {
	Resource string
	Action   string
	Name     string
}

var permissionDefs = []permissionDef{
	{"project", "read", "查看项目"},
	{"project", "create", "创建项目"},
	{"project", "update", "更新项目"},
	{"project", "delete", "删除项目"},
	{"config_group", "read", "查看配置组合"},
	{"config_group", "create", "创建配置组合"},
	{"config_group", "update", "更新配置组合"},
	{"config_group", "delete", "删除配置组合"},
	{"config_item", "read", "查看配置项"},
	{"config_item", "create", "创建配置项"},
	{"config_item", "update", "更新配置项"},
	{"config_item", "delete", "删除配置项"},
	{"config_item", "publish", "发布配置项"},
	{"config_item", "archive", "归档配置项"},
	{"config_item", "rollback", "回滚配置项"},
	{"release_strategy", "read", "查看放量策略"},
	{"release_strategy", "create", "创建放量策略"},
	{"release_strategy", "update", "更新放量策略"},
	{"release_strategy", "delete", "删除放量策略"},
	{"experiment", "read", "查看实验"},
	{"experiment", "create", "创建实验"},
	{"experiment", "manage", "管理实验"},
	{"approval", "read", "查看审批单"},
	{"approval", "create", "提交审批单"},
	{"approval", "approve", "审批通过"},
	{"approval", "reject", "审批驳回"},
	{"app", "read", "查看应用"},
	{"app", "create", "创建应用"},
	{"app", "update", "更新应用"},
	{"app", "delete", "删除应用"},
	{"device", "read", "查看设备"},
	{"device", "update", "更新设备状态"},
	{"device", "manage", "重置设备标识与匿名化"},
	{"device", "delete", "删除设备"},
	{"device_event", "read", "查看埋点事件"},
	{"analytics", "read", "执行受控SQL分析查询"},
	{"environment", "read", "查看环境"},
	{"environment", "create", "创建环境"},
	{"environment", "update", "更新环境"},
	{"environment", "delete", "删除环境"},
	{"environment", "sync", "同步环境"},
	{"ip_group", "read", "查看IP地址组"},
	{"ip_group", "create", "创建IP地址组"},
	{"ip_group", "update", "更新IP地址组"},
	{"ip_group", "delete", "删除IP地址组"},
	{"approval_rule", "read", "查看审批规则"},
	{"approval_rule", "create", "创建审批规则"},
	{"approval_rule", "update", "更新审批规则"},
	{"approval_rule", "delete", "删除审批规则"},
	{"notification", "read", "查看通知渠道"},
	{"notification", "create", "创建通知渠道"},
	{"notification", "update", "更新通知渠道"},
	{"notification", "delete", "删除通知渠道"},
	{"notification", "test", "测试通知渠道"},
	{"role", "read", "查看角色"},
	{"role", "create", "创建自定义角色"},
	{"role", "update", "更新自定义角色"},
	{"role", "delete", "删除自定义角色"},
	{"user", "manage", "管理用户"},
	{"audit_log", "read", "查看审计日志"},
	{"ai", "use", "使用 AI 助手"},
	{"ai_model", "read", "查看 AI 模型与配额"},
	{"ai_model", "manage", "管理 AI 模型与配额"},
}

type roleDef struct {
	Name        string
	Code        string
	Description string
	Perms       []string
}

func allPermKeys() []string {
	keys := make([]string, 0, len(permissionDefs))
	for _, p := range permissionDefs {
		keys = append(keys, p.Resource+":"+p.Action)
	}
	return keys
}

func readPermKeys() []string {
	keys := make([]string, 0)
	for _, p := range permissionDefs {
		if p.Action == "read" {
			keys = append(keys, p.Resource+":"+p.Action)
		}
	}
	return keys
}

// seedRBAC 以幂等方式初始化权限与角色权限映射
func seedRBAC(repo *repository.Repository) error {
	perms := make(map[string]*model.Permission, len(permissionDefs))
	for _, def := range permissionDefs {
		p, err := repo.Permission.GetByResourceAction(def.Resource, def.Action)
		if err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			p = &model.Permission{Resource: def.Resource, Action: def.Action, Name: def.Name}
			if err := repo.Permission.Create(p); err != nil {
				return err
			}
		}
		perms[def.Resource+":"+def.Action] = p
	}

	adminPerms := make([]string, 0)
	for _, p := range permissionDefs {
		if p.Resource == "user" {
			continue
		}
		adminPerms = append(adminPerms, p.Resource+":"+p.Action)
	}

	roleDefs := []roleDef{
		{"超级管理员", "super_admin", "拥有系统全部权限", allPermKeys()},
		{"管理员", "admin", "全局配置管理，不含用户管理", adminPerms},
		{"配置管理员", "config_manager", "创建/编辑/删除配置项、组合、策略与应用", []string{
			"project:read",
			"config_group:read", "config_group:create", "config_group:update", "config_group:delete",
			"config_item:read", "config_item:create", "config_item:update", "config_item:delete", "config_item:publish", "config_item:archive", "config_item:rollback",
			"release_strategy:read", "release_strategy:create", "release_strategy:update", "release_strategy:delete",
			"experiment:read", "experiment:manage",
			"approval:read", "approval:create",
			"environment:read", "environment:create", "environment:update", "environment:delete", "environment:sync",
			"ip_group:read", "ip_group:create", "ip_group:update",
			"app:read", "app:create", "app:update", "app:delete",
		}},
		{"开发人员", "developer", "创建/编辑配置项（需审批后发布）", []string{
			"project:read",
			"config_group:read",
			"config_item:read", "config_item:create", "config_item:update",
			"release_strategy:read",
			"experiment:read", "experiment:create", "experiment:manage",
			"approval:read", "approval:create",
			"environment:read",
			"ip_group:read",
			"app:read",
		}},
		{"审核人员", "auditor", "审批配置变更，查看审计日志", []string{
			"project:read", "config_group:read", "config_item:read",
			"release_strategy:read", "experiment:read", "app:read",
			"approval:read", "approval:create", "approval:approve", "approval:reject",
			"environment:read", "ip_group:read", "approval_rule:read", "notification:read",
			"audit_log:read",
		}},
		{"观察者", "viewer", "只读权限", append(readPermKeys(), "approval:read")},
	}

	for _, def := range roleDefs {
		role, err := repo.Role.GetByCode(def.Code)
		if err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			role = &model.Role{Name: def.Name, Code: def.Code, Description: def.Description}
			if err := repo.Role.Create(role); err != nil {
				return err
			}
		}
		for _, key := range def.Perms {
			if p, ok := perms[key]; ok {
				if err := repo.Role.AddPermission(role.ID, p.ID); err != nil {
					return err
				}
			}
		}
	}

	return nil
}
func seedApprovalTemplates(repo *repository.Repository) error {
	userID := uuid.Nil
	var firstUser model.User
	if err := repo.DB().Order("created_at ASC").First(&firstUser).Error; err == nil {
		userID = firstUser.ID
	}
	templates := []struct {
		Name     string
		Code     string
		Category string
		Type     string
		Mode     string
		Steps    []map[string]interface{}
	}{
		{
			Name: "生产配置双人审批", Code: "production_two_person", Category: "发布管理", Type: "config_publish", Mode: "serial",
			Steps: []map[string]interface{}{
				{"order": 1, "role_code": "config_manager", "required": true},
				{"order": 2, "role_code": "super_admin", "required": true},
			},
		},
		{
			Name: "实验上线并行审批", Code: "experiment_parallel", Category: "实验", Type: "experiment_start", Mode: "parallel",
			Steps: []map[string]interface{}{
				{"order": 1, "role_code": "config_manager", "required": true},
				{"order": 2, "role_code": "auditor", "required": true},
			},
		},
		{
			Name: "低风险任一审批人", Code: "low_risk_any_approver", Category: "发布管理", Type: "config_publish", Mode: "any",
			Steps: []map[string]interface{}{
				{"order": 1, "role_code": "config_manager", "required": false},
				{"order": 2, "role_code": "developer", "required": false},
			},
		},
	}
	for _, item := range templates {
		var existing model.ApprovalTemplate
		err := repo.DB().Unscoped().Where("code = ?", item.Code).First(&existing).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		definition, err := json.Marshal(map[string]interface{}{"steps": item.Steps})
		if err != nil {
			return err
		}
		template := &model.ApprovalTemplate{
			Name: item.Name, Code: item.Code, Description: "系统内置审批模板，可安装到项目后继续编辑。",
			Category: item.Category, ApprovalType: item.Type, Environment: "*", Priority: "normal",
			Mode: item.Mode, TimeoutAction: "hold", Definition: model.RawJSON(definition),
			Official: true, CreatedBy: userID,
		}
		if err := repo.DB().Create(template).Error; err != nil {
			return fmt.Errorf("seed approval template %s: %w", item.Code, err)
		}
	}
	return nil
}
