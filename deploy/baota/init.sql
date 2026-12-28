-- 炎黄云配置平台 - 数据库初始化脚本
-- 使用方法: psql -U yanhuang -d yanhuang -f init.sql

-- 启用 UUID 扩展
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 项目表
CREATE TABLE IF NOT EXISTS projects (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(128) NOT NULL,
    code VARCHAR(64) NOT NULL UNIQUE,
    description TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP
);

-- 配置组合表
CREATE TABLE IF NOT EXISTS config_groups (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    project_id UUID NOT NULL REFERENCES projects(id),
    name VARCHAR(128) NOT NULL,
    code VARCHAR(64) NOT NULL,
    description TEXT,
    tags TEXT[],
    owner_ids UUID[],
    status VARCHAR(16) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP
);

-- 配置项表
CREATE TABLE IF NOT EXISTS config_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    project_id UUID NOT NULL REFERENCES projects(id),
    group_id UUID NOT NULL REFERENCES config_groups(id),
    key VARCHAR(128) NOT NULL,
    value_type VARCHAR(16) NOT NULL,
    default_value TEXT NOT NULL,
    description VARCHAR(512),
    tags TEXT[],
    constraints JSONB,
    status VARCHAR(16) DEFAULT 'published',
    created_by UUID NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP
);

-- 配置版本表
CREATE TABLE IF NOT EXISTS config_versions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    config_item_id UUID NOT NULL REFERENCES config_items(id),
    version_number INT NOT NULL,
    value TEXT NOT NULL,
    change_type VARCHAR(32) NOT NULL,
    change_diff JSONB,
    published_by UUID,
    published_at TIMESTAMP DEFAULT NOW(),
    approval_id UUID,
    UNIQUE(config_item_id, version_number)
);

-- 放量策略表
CREATE TABLE IF NOT EXISTS release_strategies (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(128) NOT NULL,
    project_id UUID NOT NULL REFERENCES projects(id),
    config_group_id UUID NOT NULL REFERENCES config_groups(id),
    environment VARCHAR(32) NOT NULL,
    priority INT DEFAULT 0,
    rollout_percentage INT DEFAULT 100,
    hash_salt VARCHAR(64),
    enabled BOOLEAN DEFAULT true,
    start_time TIMESTAMP,
    end_time TIMESTAMP,
    created_by UUID NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP
);

-- 策略条件表
CREATE TABLE IF NOT EXISTS strategy_conditions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    strategy_id UUID NOT NULL REFERENCES release_strategies(id) ON DELETE CASCADE,
    dimension VARCHAR(64) NOT NULL,
    operator VARCHAR(16) NOT NULL,
    values TEXT[] NOT NULL
);

-- 策略配置覆盖表
CREATE TABLE IF NOT EXISTS strategy_overrides (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    strategy_id UUID NOT NULL REFERENCES release_strategies(id) ON DELETE CASCADE,
    config_key VARCHAR(128) NOT NULL,
    value TEXT NOT NULL
);

-- 白名单表
CREATE TABLE IF NOT EXISTS whitelists (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    strategy_id UUID NOT NULL REFERENCES release_strategies(id) ON DELETE CASCADE,
    type VARCHAR(32) NOT NULL,
    values TEXT[] NOT NULL
);

-- AB实验表
CREATE TABLE IF NOT EXISTS experiments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(128) NOT NULL,
    project_id UUID NOT NULL REFERENCES projects(id),
    config_group_id UUID NOT NULL REFERENCES config_groups(id),
    environment VARCHAR(32) NOT NULL,
    description TEXT,
    hypothesis TEXT,
    status VARCHAR(16) DEFAULT 'draft',
    hash_salt VARCHAR(64) NOT NULL,
    start_time TIMESTAMP,
    end_time TIMESTAMP,
    created_by UUID NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP
);

-- 实验变体表
CREATE TABLE IF NOT EXISTS variants (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    experiment_id UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    name VARCHAR(64) NOT NULL,
    is_control BOOLEAN DEFAULT false,
    config_values JSONB NOT NULL,
    traffic_weight INT NOT NULL
);

-- 实验定向表
CREATE TABLE IF NOT EXISTS experiment_targeting (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    experiment_id UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    dimension VARCHAR(64) NOT NULL,
    operator VARCHAR(16) NOT NULL,
    values TEXT[] NOT NULL
);

-- 实验指标表
CREATE TABLE IF NOT EXISTS experiment_metrics (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    experiment_id UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    name VARCHAR(64) NOT NULL,
    type VARCHAR(16) NOT NULL,
    unit VARCHAR(32),
    aggregation VARCHAR(16) NOT NULL,
    is_primary BOOLEAN DEFAULT false
);

-- 审批单表
CREATE TABLE IF NOT EXISTS approval_tickets (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    project_id UUID NOT NULL REFERENCES projects(id),
    type VARCHAR(32) NOT NULL,
    target_id UUID NOT NULL,
    target_snapshot JSONB NOT NULL,
    change_diff JSONB,
    environment VARCHAR(32) NOT NULL,
    status VARCHAR(16) DEFAULT 'pending',
    priority VARCHAR(16) DEFAULT 'normal',
    submitter_id UUID NOT NULL,
    submit_reason TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    resolved_at TIMESTAMP,
    deleted_at TIMESTAMP
);

-- 审批记录表
CREATE TABLE IF NOT EXISTS approval_records (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    ticket_id UUID NOT NULL REFERENCES approval_tickets(id),
    approver_id UUID NOT NULL,
    action VARCHAR(16) NOT NULL,
    comment TEXT,
    action_at TIMESTAMP DEFAULT NOW()
);

-- 用户表
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    username VARCHAR(64) NOT NULL UNIQUE,
    email VARCHAR(128) NOT NULL UNIQUE,
    password_hash VARCHAR(128) NOT NULL,
    full_name VARCHAR(128),
    status VARCHAR(16) DEFAULT 'active',
    need_change_password BOOLEAN DEFAULT false,
    totp_enabled BOOLEAN DEFAULT FALSE,
    totp_secret TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP
);

-- 角色表
CREATE TABLE IF NOT EXISTS roles (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(64) NOT NULL UNIQUE,
    code VARCHAR(32) NOT NULL UNIQUE,
    description VARCHAR(256),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP
);

-- 权限表
CREATE TABLE IF NOT EXISTS permissions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    resource VARCHAR(64) NOT NULL,
    action VARCHAR(32) NOT NULL,
    name VARCHAR(128) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(resource, action)
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_permissions_resource_action ON permissions(resource, action);

-- 用户角色关联表
CREATE TABLE IF NOT EXISTS user_roles (
    user_id UUID NOT NULL REFERENCES users(id),
    role_id UUID NOT NULL REFERENCES roles(id),
    project_id UUID,
    PRIMARY KEY (user_id, role_id)
);

-- 角色权限关联表
CREATE TABLE IF NOT EXISTS role_permissions (
    role_id UUID NOT NULL REFERENCES roles(id),
    permission_id UUID NOT NULL REFERENCES permissions(id),
    PRIMARY KEY (role_id, permission_id)
);

-- 审计日志表
CREATE TABLE IF NOT EXISTS audit_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    actor_id UUID NOT NULL,
    action VARCHAR(64) NOT NULL,
    resource_type VARCHAR(64) NOT NULL,
    resource_id UUID,
    before_snapshot JSONB,
    after_snapshot JSONB,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

-- 应用表
CREATE TABLE IF NOT EXISTS apps (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    project_id UUID NOT NULL REFERENCES projects(id),
    name VARCHAR(128) NOT NULL,
    package_name VARCHAR(128) NOT NULL UNIQUE,
    app_key VARCHAR(64) NOT NULL UNIQUE,
    app_secret VARCHAR(128) NOT NULL,
    description VARCHAR(512),
    status VARCHAR(16) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP
);

-- 设备注册表
CREATE TABLE IF NOT EXISTS devices (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    project_id UUID NOT NULL REFERENCES projects(id),
    environment VARCHAR(32) NOT NULL,
    device_id VARCHAR(128) NOT NULL,
    app_id UUID NOT NULL REFERENCES apps(id),
    brand VARCHAR(64),
    model VARCHAR(128),
    os VARCHAR(32),
    os_version VARCHAR(64),
    app_version VARCHAR(64),
    status VARCHAR(16) DEFAULT 'registered',
    consent_granted BOOLEAN DEFAULT FALSE,
    first_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen_at TIMESTAMPTZ,
    event_count BIGINT DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- 设备埋点事件表（按 UTC 日期 RANGE 分区；应用启动会补建每日分区）
CREATE TABLE IF NOT EXISTS device_events (
    id UUID NOT NULL DEFAULT uuid_generate_v4(),
    event_id VARCHAR(128) NOT NULL,
    project_id UUID NOT NULL REFERENCES projects(id),
    app_id UUID NOT NULL REFERENCES apps(id),
    device_id VARCHAR(128) NOT NULL,
    environment VARCHAR(32) NOT NULL DEFAULT '',
    event_name VARCHAR(64) NOT NULL,
    event_time TIMESTAMPTZ NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    payload_bytes BIGINT NOT NULL DEFAULT 0,
    ingested_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (id, event_time)
) PARTITION BY RANGE (event_time);

-- 环境实体表
CREATE TABLE IF NOT EXISTS environments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    project_id UUID NOT NULL REFERENCES projects(id),
    code VARCHAR(64) NOT NULL,
    name VARCHAR(128) NOT NULL,
    description TEXT,
    sort INT DEFAULT 0,
    status VARCHAR(16) DEFAULT 'active',
    is_default BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- IP 地址组
CREATE TABLE IF NOT EXISTS ip_groups (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    project_id UUID NOT NULL REFERENCES projects(id),
    name VARCHAR(128) NOT NULL,
    code VARCHAR(64) NOT NULL,
    description TEXT,
    tags TEXT[],
    status VARCHAR(16) DEFAULT 'active',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS ip_addresses (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    group_id UUID NOT NULL REFERENCES ip_groups(id),
    cidr VARCHAR(128) NOT NULL,
    comment VARCHAR(256),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- 审批规则
CREATE TABLE IF NOT EXISTS approval_rules (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    project_id UUID NOT NULL REFERENCES projects(id),
    name VARCHAR(128) NOT NULL,
    type VARCHAR(32) NOT NULL,
    environment VARCHAR(32) NOT NULL DEFAULT '*',
    priority VARCHAR(16) DEFAULT 'normal',
    mode VARCHAR(16) DEFAULT 'serial',
    timeout_seconds INT DEFAULT 0,
    timeout_action VARCHAR(16) DEFAULT 'hold',
    enabled BOOLEAN DEFAULT TRUE,
    notify_channel_ids UUID[],
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS approval_rule_steps (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    rule_id UUID NOT NULL REFERENCES approval_rules(id),
    "order" INT NOT NULL,
    approver_id UUID,
    role_code VARCHAR(32),
    required BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS notification_channels (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    project_id UUID NOT NULL REFERENCES projects(id),
    name VARCHAR(128) NOT NULL,
    type VARCHAR(32) NOT NULL,
    enabled BOOLEAN DEFAULT TRUE,
    config_encrypted TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS approval_notification_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    ticket_id UUID NOT NULL REFERENCES approval_tickets(id),
    channel_id UUID NOT NULL REFERENCES notification_channels(id),
    event VARCHAR(32) NOT NULL,
    status VARCHAR(16) NOT NULL,
    error TEXT,
    sent_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- AB 实验指标上报表（按日 RANGE 分区）
CREATE TABLE IF NOT EXISTS experiment_metric_reports (
    id UUID NOT NULL DEFAULT uuid_generate_v4(),
    report_id VARCHAR(128) NOT NULL,
    project_id UUID NOT NULL REFERENCES projects(id),
    experiment_id UUID NOT NULL REFERENCES experiments(id),
    variant_id UUID NOT NULL REFERENCES variants(id),
    metric_name VARCHAR(64) NOT NULL,
    value DOUBLE PRECISION NOT NULL DEFAULT 0,
    count BIGINT NOT NULL DEFAULT 1,
    device_id VARCHAR(128) NOT NULL DEFAULT '',
    reported_at TIMESTAMPTZ NOT NULL,
    ingested_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    PRIMARY KEY (id, reported_at)
) PARTITION BY RANGE (reported_at);

-- 创建索引
CREATE UNIQUE INDEX IF NOT EXISTS idx_project_group_code ON config_groups(project_id, code) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_project_key ON config_items(project_id, key) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_config_items_group ON config_items(group_id);
CREATE INDEX IF NOT EXISTS idx_config_items_key ON config_items(project_id, key);
CREATE INDEX IF NOT EXISTS idx_config_versions_item ON config_versions(config_item_id, version_number DESC);
CREATE INDEX IF NOT EXISTS idx_strategies_group_env ON release_strategies(config_group_id, environment);
CREATE INDEX IF NOT EXISTS idx_experiments_status ON experiments(project_id, status);
CREATE INDEX IF NOT EXISTS idx_approval_tickets_status ON approval_tickets(project_id, status);
CREATE INDEX IF NOT EXISTS idx_audit_logs_actor ON audit_logs(actor_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_logs_resource ON audit_logs(resource_type, resource_id);
CREATE INDEX IF NOT EXISTS idx_apps_project ON apps(project_id);
CREATE INDEX IF NOT EXISTS idx_apps_package ON apps(package_name);
CREATE INDEX IF NOT EXISTS idx_apps_key ON apps(app_key);
CREATE UNIQUE INDEX IF NOT EXISTS idx_device_project_env_id ON devices(project_id, environment, device_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_devices_app ON devices(app_id);
CREATE INDEX IF NOT EXISTS idx_devices_status_last_seen ON devices(project_id, environment, status, last_seen_at DESC);
CREATE INDEX IF NOT EXISTS idx_devices_created ON devices(project_id, created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_device_events_event_id_time ON device_events(event_id, event_time);
CREATE INDEX IF NOT EXISTS idx_device_events_device_time ON device_events(project_id, environment, device_id, event_time DESC);
CREATE INDEX IF NOT EXISTS idx_device_events_name_time ON device_events(project_id, environment, event_name, event_time DESC);
CREATE INDEX IF NOT EXISTS idx_device_events_time ON device_events(event_time DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_environment_project_code ON environments(project_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_environments_project_sort ON environments(project_id, sort, created_at);
CREATE UNIQUE INDEX IF NOT EXISTS idx_ip_group_project_code ON ip_groups(project_id, code) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_ip_addresses_group ON ip_addresses(group_id);
CREATE INDEX IF NOT EXISTS idx_approval_rules_project_lookup ON approval_rules(project_id, type, environment, enabled);
CREATE INDEX IF NOT EXISTS idx_approval_rule_steps_rule_order ON approval_rule_steps(rule_id, "order");
CREATE INDEX IF NOT EXISTS idx_notification_channels_project ON notification_channels(project_id, enabled);
CREATE INDEX IF NOT EXISTS idx_approval_notification_logs_ticket ON approval_notification_logs(ticket_id, created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_experiment_metric_reports_id_time ON experiment_metric_reports(report_id, reported_at);
CREATE INDEX IF NOT EXISTS idx_experiment_metric_reports_variant_time ON experiment_metric_reports(experiment_id, variant_id, metric_name, reported_at DESC);
CREATE INDEX IF NOT EXISTS idx_experiment_metric_reports_project_time ON experiment_metric_reports(project_id, experiment_id, reported_at DESC);

-- 插入默认角色
INSERT INTO roles (name, code, description) VALUES
('超级管理员', 'super_admin', '拥有系统全部权限'),
('管理员', 'admin', '用户角色分配、全局配置管理'),
('配置管理员', 'config_manager', '创建/编辑/删除配置项与组合'),
('开发人员', 'developer', '创建/编辑配置项（需审批后发布）'),
('审核人员', 'auditor', '审批配置变更，查看审计日志'),
('观察者', 'viewer', '只读权限')
ON CONFLICT (code) DO NOTHING;

-- 插入默认权限
INSERT INTO permissions (resource, action, name) VALUES
('project', 'read', '查看项目'),
('project', 'create', '创建项目'),
('project', 'update', '更新项目'),
('project', 'delete', '删除项目'),
('config_group', 'create', '创建配置组合'),
('config_group', 'read', '查看配置组合'),
('config_group', 'update', '更新配置组合'),
('config_group', 'delete', '删除配置组合'),
('config_item', 'create', '创建配置项'),
('config_item', 'read', '查看配置项'),
('config_item', 'update', '更新配置项'),
('config_item', 'delete', '删除配置项'),
('config_item', 'publish', '发布配置项'),
('config_item', 'archive', '归档配置项'),
('config_item', 'rollback', '回滚配置项'),
('release_strategy', 'read', '查看放量策略'),
('release_strategy', 'create', '创建放量策略'),
('release_strategy', 'update', '更新放量策略'),
('release_strategy', 'delete', '删除放量策略'),
('experiment', 'create', '创建实验'),
('experiment', 'read', '查看实验'),
('experiment', 'manage', '管理实验'),
('approval', 'read', '查看审批单'),
('approval', 'create', '提交审批单'),
('approval', 'approve', '审批通过'),
('approval', 'reject', '审批驳回'),
('app', 'read', '查看应用'),
('app', 'create', '创建应用'),
('app', 'update', '更新应用'),
('app', 'delete', '删除应用'),
('device', 'read', '查看设备'),
('device', 'update', '更新设备状态'),
('device', 'delete', '删除设备'),
('device_event', 'read', '查看埋点事件'),
('environment', 'read', '查看环境'),
('environment', 'create', '创建环境'),
('environment', 'update', '更新环境'),
('environment', 'delete', '删除环境'),
('environment', 'sync', '同步环境'),
('ip_group', 'read', '查看IP地址组'),
('ip_group', 'create', '创建IP地址组'),
('ip_group', 'update', '更新IP地址组'),
('ip_group', 'delete', '删除IP地址组'),
('approval_rule', 'read', '查看审批规则'),
('approval_rule', 'create', '创建审批规则'),
('approval_rule', 'update', '更新审批规则'),
('approval_rule', 'delete', '删除审批规则'),
('notification', 'read', '查看通知渠道'),
('notification', 'create', '创建通知渠道'),
('notification', 'update', '更新通知渠道'),
('notification', 'delete', '删除通知渠道'),
('notification', 'test', '测试通知渠道'),
('user', 'manage', '管理用户'),
('audit_log', 'read', '查看审计日志')
ON CONFLICT (resource, action) DO NOTHING;

-- 为超级管理员角色分配所有权限
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r, permissions p
WHERE r.code = 'super_admin'
ON CONFLICT DO NOTHING;

-- 为管理员角色分配权限
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r, permissions p
WHERE r.code = 'admin' AND p.resource != 'user'
ON CONFLICT DO NOTHING;

-- 为观察者角色分配只读权限
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r, permissions p
WHERE r.code = 'viewer' AND p.action IN ('read')
ON CONFLICT DO NOTHING;

-- 创建默认管理员用户 (密码: admin)
-- 密码使用 bcrypt 加密
INSERT INTO users (username, email, password_hash, full_name, status, need_change_password) VALUES
('admin', 'admin@yanhuang.local', '$2a$10$2gJPn/O/JZSJrMAFurV6/./dKCpnlbPGDPMHPladtA6L8sWFhfhTi', '系统管理员', 'active', true)
ON CONFLICT (username) DO NOTHING;

-- 为默认管理员分配超级管理员角色
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM users u, roles r
WHERE u.username = 'admin' AND r.code = 'super_admin'
ON CONFLICT DO NOTHING;