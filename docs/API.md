# 炎黄云配置平台 - API 接口文档

> 版本：v1.2  
> 更新时间：2026-12-29  
> Base URL：`http://your-domain:8080/api/v1`

---

## 目录

1. [认证接口](#1-认证接口)
2. [用户管理](#2-用户管理)
3. [项目管理](#3-项目管理)
4. [配置组合管理](#4-配置组合管理)
5. [配置项管理](#5-配置项管理)
6. [放量策略管理](#6-放量策略管理)
7. [AB实验管理](#7-ab实验管理)
8. [审批管理](#8-审批管理)
9. [应用管理](#9-应用管理)
10. [客户端配置获取](#10-客户端配置获取)
11. [WebSocket推送](#11-websocket推送)
12. [审计日志](#12-审计日志)
13. [概览统计](#13-概览统计)
14. [设备注册、存活指标与埋点上报](#14-设备注册存活指标与埋点上报)
15. [环境实体、发布归档与跨环境同步](#15-环境实体发布归档与跨环境同步)
16. [IP 地理定向与 IP 地址组](#16-ip-地理定向与-ip-地址组)
17. [审批规则、超时与通知渠道](#17-审批规则超时与通知渠道)
18. [实验指标看板与胜出推荐](#18-实验指标看板与胜出推荐)
19. [安全、可观测性与运维接口](#19-安全可观测性与运维接口)
20. [子用户与自定义角色权限](#20-子用户与自定义角色权限)
21. [受控 SQL 分析与数据导出](#21-受控-sql-分析与数据导出)
22. [跨环境同步冲突预览与回滚](#22-跨环境同步冲突预览与回滚)
23. [设备标识重置与匿名化](#23-设备标识重置与匿名化)
24. [审批模板市场与字段级变更审查](#24-审批模板市场与字段级变更审查)
25. [运营工作台](#25-运营工作台)
26. [AI 助手、模型与成本配额](#26-ai-助手模型与成本配额)

---

## 通用说明

### 请求头

| Header | 值 | 说明 |
|--------|-----|------|
| Content-Type | application/json | POST/PUT 请求必须 |
| Authorization | Bearer {token} | 需要认证的接口必须 |

### 通用响应格式

```json
{
  "code": 0,
  "data": {},
  "message": "success"
}
```

### 错误响应格式

```json
{
  "code": 400,
  "error": "错误信息"
}
```

### 分页参数

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| page | int | 1 | 页码 |
| page_size | int | 20 | 每页数量（最大100） |

### 分页响应

```json
{
  "code": 0,
  "data": {
    "items": [],
    "total": 100,
    "page": 1,
    "page_size": 20
  }
}
```

---

## 1. 认证接口

### 1.1 用户注册

**POST** `/auth/register`

> 默认关闭，仅在服务端设置 `YANHUANG_AUTH_ALLOW_REGISTER=true` 时可用。

**请求参数：**

```json
{
  "username": "string (必填)",
  "email": "string (必填)",
  "password": "string (必填，至少8位且包含字母和数字)",
  "full_name": "string (选填)"
}
```

**示例请求：**

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "ChangeMe123",
    "full_name": "测试用户"
  }'
```

**成功响应：**

```json
{
  "code": 0,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "username": "testuser",
    "email": "test@example.com"
  }
}
```

---

### 1.2 用户登录

**POST** `/auth/login`

**请求参数：**

```json
{
  "username": "string (必填)",
  "password": "string (必填，明文，后端 bcrypt 校验)"
}
```

**成功响应：**

```json
{
  "code": 0,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "force_change_password": true
  }
}
```

**说明：**
- `force_change_password` 为 `true` 时，前端需要弹窗强制用户修改密码
- 默认管理员账号 `admin/admin`，首次登录必须修改密码

---

### 1.3 获取当前用户信息

**GET** `/me`

**需要认证：** 是

**成功响应：**

```json
{
  "code": 0,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "username": "admin",
    "email": "admin@yanhuang.local",
    "full_name": "系统管理员",
    "status": "active",
    "need_change_password": false,
    "roles": [],
    "created_at": "2026-06-02T00:00:00Z"
  }
}
```

---

## 2. 用户管理

### 2.1 获取用户列表

**GET** `/users`

**需要认证：** 是

**查询参数：**

| 参数 | 类型 | 说明 |
|------|------|------|
| page | int | 页码 |
| page_size | int | 每页数量 |

---

### 2.2 创建用户

**POST** `/users`

**需要认证：** 是

**请求参数：**

```json
{
  "username": "string (必填)",
  "email": "string (必填)",
  "password": "string (必填，至少8位且包含字母和数字)"
  "full_name": "string (选填)"
}
```

---

### 2.3 获取用户详情

**GET** `/users/{id}`

**需要认证：** 是

**路径参数：**

| 参数 | 类型 | 说明 |
|------|------|------|
| id | uuid | 用户ID |

---

### 2.4 更新用户

**PUT** `/users/{id}`

**需要认证：** 是

**请求参数：**

```json
{
  "full_name": "string (必填)",
  "email": "string (必填)"
}
```

---

### 2.5 删除用户

**DELETE** `/users/{id}`

**需要认证：** 是

---

### 2.6 修改密码

**POST** `/users/{id}/change-password`

**需要认证：** 是

**请求参数：**

```json
{
  "old_password": "string (必填，明文)",
  "new_password": "string (必填，明文，至少8位且包含字母和数字)"
}
```

---

### 2.6.1 管理员重置密码

**POST** `/users/{id}/reset-password`

**需要认证：** 是（`user:update` 权限）

**请求参数：**

```json
{
  "new_password": "string (必填，至少8位且包含字母和数字)"
}
```

重置后用户下次登录需强制修改密码。

---

### 2.7 添加用户角色

**POST** `/users/{id}/roles`

**需要认证：** 是

**请求参数：**

```json
{
  "role_id": "uuid (必填)",
  "project_id": "uuid (选填，为空表示全局角色)"
}
```

---

### 2.8 移除用户角色

**DELETE** `/users/{id}/roles/{role_id}`

**需要认证：** 是（`user:manage` 权限）

可选查询参数 `project_id` 用于移除项目维度角色；不传时移除全局角色（`project_id IS NULL`）。

---

## 3. 项目管理

### 3.1 获取项目列表

**GET** `/projects`

**需要认证：** 是

---

### 3.2 创建项目

**POST** `/projects`

**需要认证：** 是

**请求参数：**

```json
{
  "name": "string (必填)",
  "code": "string (必填，唯一)",
  "description": "string (选填)"
}
```

**成功响应：**

```json
{
  "code": 0,
  "data": {
    "id": "uuid",
    "name": "测试项目",
    "code": "test_project",
    "description": "项目描述",
    "created_at": "2026-06-02T00:00:00Z"
  }
}
```

---

### 3.3 获取项目详情

**GET** `/projects/{id}`

**需要认证：** 是

---

### 3.4 更新项目

**PUT** `/projects/{id}`

**需要认证：** 是

**请求参数：**

```json
{
  "name": "string (必填)",
  "description": "string (选填)"
}
```

---

### 3.5 删除项目

**DELETE** `/projects/{id}`

**需要认证：** 是

---

## 4. 配置组合管理

### 4.1 获取项目下的配置组合列表

**GET** `/projects/{project_id}/config-groups`

**需要认证：** 是

---

### 4.2 创建配置组合

**POST** `/projects/{project_id}/config-groups`

**需要认证：** 是

**请求参数：**

```json
{
  "name": "string (必填)",
  "code": "string (必填)",
  "description": "string (选填)",
  "tags": ["string"] (选填),
  "owner_ids": ["uuid"] (选填)
}
```

**成功响应：**

```json
{
  "code": 0,
  "data": {
    "id": "uuid",
    "project_id": "uuid",
    "name": "首页推荐策略",
    "code": "homepage_recommend",
    "description": "首页推荐相关配置",
    "tags": ["首页", "推荐"],
    "owner_ids": [],
    "status": "active",
    "created_at": "2026-06-02T00:00:00Z"
  }
}
```

---

### 4.3 获取配置组合详情

**GET** `/config-groups/{id}`

**需要认证：** 是

**成功响应（含配置项）：**

```json
{
  "code": 0,
  "data": {
    "id": "uuid",
    "name": "首页推荐策略",
    "code": "homepage_recommend",
    "config_items": [
      {
        "id": "uuid",
        "key": "max_retry",
        "value_type": "number",
        "default_value": "3",
        "description": "最大重试次数"
      }
    ]
  }
}
```

---

### 4.4 更新配置组合

**PUT** `/config-groups/{id}`

**需要认证：** 是

**请求参数：**

```json
{
  "name": "string (必填)",
  "description": "string (选填)",
  "tags": ["string"] (选填),
  "owner_ids": ["uuid"] (选填)
}
```

---

### 4.5 删除配置组合

**DELETE** `/config-groups/{id}`

**需要认证：** 是

---

### 4.6 获取配置组合下的配置项列表

**GET** `/config-groups/{group_id}/config-items`

**需要认证：** 是

---

## 5. 配置项管理

### 5.1 获取项目下的配置项列表

**GET** `/projects/{project_id}/config-items`

**需要认证：** 是

**查询参数：**

| 参数 | 类型 | 说明 |
|------|------|------|
| keyword | string | 搜索关键词（key或description） |
| page | int | 页码 |
| page_size | int | 每页数量 |

---

### 5.2 创建配置项

**POST** `/config-groups/{group_id}/config-items`（也兼容 `/projects/{project_id}/config-items`，请求体需含 `group_id`）

**需要认证：** 是

**请求参数：**

```json
{
  "key": "string (必填，格式 snake_case)",
  "value_type": "string (必填：number/string/boolean)",
  "default_value": "string (必填)",
  "description": "string (选填)",
  "tags": ["string"] (选填),
  "constraints": {} (选填)
}
```

**constraints 示例：**

```json
// number 类型
{
  "min": 0,
  "max": 100,
  "step": 0.1
}

// string 类型
{
  "max_length": 256,
  "pattern": "^[a-z_]+$"
}
```

**成功响应：**

```json
{
  "code": 0,
  "data": {
    "id": "uuid",
    "project_id": "uuid",
    "group_id": "uuid",
    "key": "max_retry",
    "value_type": "number",
    "default_value": "3",
    "description": "最大重试次数",
    "tags": [],
    "constraints": {},
    "status": "published",
    "created_by": "uuid",
    "created_at": "2026-06-02T00:00:00Z"
  }
}
```

---

### 5.3 获取配置项详情

**GET** `/config-items/{id}`

**需要认证：** 是

**成功响应（含版本历史）：**

```json
{
  "code": 0,
  "data": {
    "id": "uuid",
    "key": "max_retry",
    "value_type": "number",
    "default_value": "5",
    "versions": [
      {
        "id": "uuid",
        "version_number": 2,
        "value": "5",
        "change_type": "update",
        "change_diff": {
          "old_value": "3",
          "new_value": "5"
        },
        "published_by": "uuid",
        "published_at": "2026-06-02T12:00:00Z"
      }
    ]
  }
}
```

---

### 5.4 更新配置项

**PUT** `/config-items/{id}`

**需要认证：** 是

**请求参数：**

```json
{
  "value": "string (必填)",
  "description": "string (选填)",
  "tags": ["string"] (选填),
  "constraints": {} (选填)
}
```

**说明：** 更新会自动创建新版本

---

### 5.5 删除配置项

**DELETE** `/config-items/{id}`

**需要认证：** 是

---

### 5.6 获取配置项版本历史

**GET** `/config-items/{id}/versions`

**需要认证：** 是

**成功响应：**

```json
{
  "code": 0,
  "data": {
    "items": [
      {
        "id": "uuid",
        "config_item_id": "uuid",
        "version_number": 3,
        "value": "5",
        "change_type": "update",
        "change_diff": {
          "old_value": "3",
          "new_value": "5"
        },
        "published_by": "uuid",
        "published_at": "2026-06-02T12:00:00Z"
      },
      {
        "id": "uuid",
        "config_item_id": "uuid",
        "version_number": 2,
        "value": "3",
        "change_type": "update",
        "change_diff": {
          "old_value": "2",
          "new_value": "3"
        },
        "published_by": "uuid",
        "published_at": "2026-06-02T10:00:00Z"
      },
      {
        "id": "uuid",
        "config_item_id": "uuid",
        "version_number": 1,
        "value": "2",
        "change_type": "create",
        "change_diff": {
          "new_value": "2"
        },
        "published_by": "uuid",
        "published_at": "2026-06-02T08:00:00Z"
      }
    ],
    "total": 3
  }
}
```

---

### 5.7 回滚配置项

**POST** `/config-items/{id}/rollback`

**需要认证：** 是

**请求参数：**

```json
{
  "version_id": "uuid (必填，要回滚到的版本ID)"
}
```

**成功响应：**

```json
{
  "code": 0,
  "data": {
    "id": "uuid",
    "key": "max_retry",
    "default_value": "3",
    "versions": [...]
  }
}
```

---

## 6. 放量策略管理

### 6.1 获取项目下的放量策略列表

**GET** `/projects/{project_id}/release-strategies`

**需要认证：** 是

---

### 6.2 创建放量策略

**POST** `/projects/{project_id}/release-strategies`

**需要认证：** 是

**请求参数：**

```json
{
  "name": "string (必填)",
  "config_group_id": "uuid (必填)",
  "environment": "string (必填：dev/staging/production)",
  "priority": 0,
  "rollout_percentage": 100,
  "hash_salt": "string (选填)",
  "enabled": true,
  "conditions": [
    {
      "dimension": "string (brand/model/os/os_version/app_version)",
      "operator": "string (in/not_in/eq)",
      "values": ["string"]
    }
  ],
  "overrides": [
    {
      "config_key": "string",
      "value": "string"
    }
  ],
  "whitelists": [
    {
      "type": "string (device_id/ip/user_id)",
      "values": ["string"]
    }
  ]
}
```

**示例请求：**

```json
{
  "name": "小米手机灰度放量",
  "config_group_id": "550e8400-e29b-41d4-a716-446655440000",
  "environment": "production",
  "priority": 100,
  "rollout_percentage": 20,
  "hash_salt": "random_salt_123",
  "enabled": true,
  "conditions": [
    {
      "dimension": "brand",
      "operator": "in",
      "values": ["Xiaomi", "Redmi", "POCO"]
    },
    {
      "dimension": "os",
      "operator": "eq",
      "values": ["Android"]
    },
    {
      "dimension": "os_version",
      "operator": "in",
      "values": ["14", "15"]
    }
  ],
  "overrides": [
    {
      "config_key": "max_retry",
      "value": "5"
    },
    {
      "config_key": "enable_cache",
      "value": "true"
    }
  ],
  "whitelists": [
    {
      "type": "device_id",
      "values": ["test-device-001", "test-device-002"]
    }
  ]
}
```

---

### 6.3 获取放量策略详情

**GET** `/release-strategies/{id}`

**需要认证：** 是

---

### 6.4 更新放量策略

**PUT** `/release-strategies/{id}`

**需要认证：** 是

---

### 6.5 删除放量策略

**DELETE** `/release-strategies/{id}`

**需要认证：** 是

---

## 7. AB实验管理

### 7.1 获取项目下的实验列表

**GET** `/projects/{project_id}/experiments`

**需要认证：** 是

---

### 7.2 创建实验

**POST** `/projects/{project_id}/experiments`

**需要认证：** 是

**请求参数：**

```json
{
  "name": "string (必填)",
  "config_group_id": "uuid (必填)",
  "environment": "string (必填：dev/staging/production)",
  "description": "string (选填)",
  "hypothesis": "string (选填)",
  "variants": [
    {
      "name": "string (必填)",
      "is_control": false,
      "config_values": {
        "key1": "value1",
        "key2": "value2"
      },
      "traffic_weight": 50
    }
  ],
  "targeting": [
    {
      "dimension": "string",
      "operator": "string",
      "values": ["string"]
    }
  ],
  "metrics": [
    {
      "name": "string (必填)",
      "type": "string (counter/gauge/histogram)",
      "unit": "string",
      "aggregation": "string (sum/avg/p50/p95/p99)",
      "is_primary": false
    }
  ]
}
```

**示例请求：**

```json
{
  "name": "首页推荐算法实验",
  "config_group_id": "550e8400-e29b-41d4-a716-446655440000",
  "environment": "production",
  "description": "测试不同推荐算法对点击率的影响",
  "hypothesis": "将推荐刷新间隔从30s降低到15s可提升点击率",
  "variants": [
    {
      "name": "对照组",
      "is_control": true,
      "config_values": {
        "refresh_interval_sec": 30,
        "max_items": 10
      },
      "traffic_weight": 50
    },
    {
      "name": "方案A-高频刷新",
      "is_control": false,
      "config_values": {
        "refresh_interval_sec": 15,
        "max_items": 10
      },
      "traffic_weight": 25
    },
    {
      "name": "方案B-大列表",
      "is_control": false,
      "config_values": {
        "refresh_interval_sec": 30,
        "max_items": 20
      },
      "traffic_weight": 25
    }
  ],
  "targeting": [
    {
      "dimension": "ip_region",
      "operator": "in",
      "values": ["一线城市"]
    }
  ],
  "metrics": [
    {
      "name": "点击率",
      "type": "counter",
      "aggregation": "avg",
      "is_primary": true
    },
    {
      "name": "页面停留时长",
      "type": "histogram",
      "unit": "秒",
      "aggregation": "p50",
      "is_primary": false
    }
  ]
}
```

**说明：**
- 变体数量必须 >= 2
- 所有变体的 `traffic_weight` 总和必须等于 100
- 只有 `draft` 状态的实验可以编辑和删除

---

### 7.3 获取实验详情

**GET** `/experiments/{id}`

**需要认证：** 是

---

### 7.4 更新实验

**PUT** `/experiments/{id}`

**需要认证：** 是

**说明：** 只有 `draft` 状态的实验可以更新

---

### 7.5 删除实验

**DELETE** `/experiments/{id}`

**需要认证：** 是

**说明：** 只有 `draft` 状态的实验可以删除

---

### 7.6 启动实验

**POST** `/experiments/{id}/start`

**需要认证：** 是

**说明：** 只有 `ready` 或 `paused` 状态的实验可以启动

---

### 7.7 暂停实验

**POST** `/experiments/{id}/pause`

**需要认证：** 是

**说明：** 只有 `running` 状态的实验可以暂停

---

### 7.8 恢复实验

**POST** `/experiments/{id}/resume`

**需要认证：** 是

**说明：** 只有 `paused` 状态的实验可以恢复

---

### 7.9 终止实验

**POST** `/experiments/{id}/terminate`

**需要认证：** 是

**说明：** 只有 `running` 或 `paused` 状态的实验可以终止

---

### 7.10 结束实验（选择胜出变体）

**POST** `/experiments/{id}/conclude`

**需要认证：** 是

**请求参数：**

```json
{
  "winning_variant_id": "uuid (必填)"
}
```

---

## 8. 审批管理

### 8.1 获取待我审批的列表

**GET** `/approvals/pending`

**需要认证：** 是

---

### 8.2 获取我发起的审批列表

**GET** `/approvals/my`

**需要认证：** 是

---

### 8.3 获取项目下的审批列表

**GET** `/projects/{project_id}/approvals`

**需要认证：** 是

**查询参数：**

| 参数 | 类型 | 说明 |
|------|------|------|
| status | string | 状态筛选（pending/approved/rejected/completed/cancelled） |

---

### 8.4 创建审批单

**POST** `/approvals`

**需要认证：** 是（`approval:create` 权限）

**请求参数：**

```json
{
  "project_id": "uuid (必填，所属项目ID)",
  "type": "string (必填：config_publish/config_rollback/experiment_start/experiment_stop/strategy_change)",
  "target_id": "uuid (必填，关联对象ID)",
  "target_snapshot": {} (必填，提交时的完整快照),
  "change_diff": {} (选填，变更差异),
  "environment": "string (必填：dev/staging/production)",
  "priority": "string (选填：low/normal/high/critical，默认normal)",
  "submit_reason": "string (选填)"
}
```

---

### 8.5 获取审批单详情

**GET** `/approvals/{id}`

**需要认证：** 是

**成功响应：**

```json
{
  "code": 0,
  "data": {
    "id": "uuid",
    "project_id": "uuid",
    "type": "config_publish",
    "target_id": "uuid",
    "target_snapshot": {},
    "change_diff": {},
    "environment": "production",
    "status": "pending",
    "priority": "normal",
    "submitter_id": "uuid",
    "submit_reason": "更新首页推荐配置",
    "records": [
      {
        "id": "uuid",
        "ticket_id": "uuid",
        "approver_id": "uuid",
        "action": "approve",
        "comment": "同意",
        "action_at": "2026-06-02T12:00:00Z"
      }
    ],
    "created_at": "2026-06-02T10:00:00Z",
    "resolved_at": "2026-06-02T12:00:00Z"
  }
}
```

---

### 8.6 通过审批

**POST** `/approvals/{id}/approve`

**需要认证：** 是

**请求参数：**

```json
{
  "comment": "string (选填，审批意见)"
}
```

---

### 8.7 驳回审批

**POST** `/approvals/{id}/reject`

**需要认证：** 是

**请求参数：**

```json
{
  "comment": "string (选填，驳回原因)"
}
```

---

### 8.8 添加评论

**POST** `/approvals/{id}/comment`

**需要认证：** 是

**请求参数：**

```json
{
  "comment": "string (必填)"
}
```

---

### 8.9 撤回审批

**POST** `/approvals/{id}/cancel`

**需要认证：** 是

**说明：** 只有提交人可以撤回，且只有 `pending` 状态可以撤回

---

## 9. 应用管理

### 9.1 获取项目下的应用列表

**GET** `/projects/{project_id}/apps`

**需要认证：** 是

---

### 9.2 创建应用

**POST** `/apps`

**需要认证：** 是

**请求参数：**

```json
{
  "project_id": "uuid (必填)",
  "name": "string (必填)",
  "package_name": "string (必填，格式：com.example.app)",
  "description": "string (选填)"
}
```

**成功响应：**

```json
{
  "code": 0,
  "data": {
    "id": "uuid",
    "project_id": "uuid",
    "name": "示例应用",
    "package_name": "com.example.app",
    "app_key": "a1b2c3d4e5f6...",
    "app_secret": "xxxxxxxxxxxx...(仅创建时返回)",
    "description": "应用描述",
    "status": "active",
    "created_at": "2026-06-02T00:00:00Z"
  }
}
```

**重要提示：** `app_secret` 仅在创建时返回一次，请妥善保管！

---

### 9.3 获取应用详情

**GET** `/apps/{id}`

**需要认证：** 是

---

### 9.4 更新应用

**PUT** `/apps/{id}`

**需要认证：** 是

**请求参数：**

```json
{
  "name": "string (必填)",
  "description": "string (选填)"
}
```

---

### 9.5 删除应用

**DELETE** `/apps/{id}`

**需要认证：** 是

---

### 9.6 重新生成 App Key

**POST** `/apps/{id}/regenerate-key`

**需要认证：** 是

**成功响应：**

```json
{
  "code": 0,
  "data": {
    "app_key": "新的App Key",
    "app_secret": "新的App Secret"
  }
}
```

**说明：** 重新生成后，旧的 App Key 立即失效

---

### 9.7 启用/禁用应用

**POST** `/apps/{id}/status`

**需要认证：** 是（`app:update` 权限）

**请求参数：**

```json
{
  "status": "active | disabled"
}
```

**说明：** 禁用后的应用无法通过客户端配置获取接口拉取配置。

---

## 10. 客户端配置获取

### 10.1 获取项目全部配置

**GET** `/configs/{project_id}/{environment}`

**不需要认证**（使用 App Key 验证）

**路径参数：**

| 参数 | 类型 | 说明 |
|------|------|------|
| project_id | uuid | 项目ID |
| environment | string | 环境（dev/staging/production） |

**查询参数：**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| app_key | string | 是 | 应用 App Key |
| package_name | string | 是 | 应用包名 |
| device_id | string | 是 | 设备唯一标识 |
| device_brand | string | 否 | 设备品牌（如 Xiaomi） |
| device_model | string | 否 | 设备型号（如 Redmi K80） |
| device_os | string | 否 | 操作系统（如 Android） |
| device_os_version | string | 否 | 系统版本（如 14） |
| app_version | string | 否 | 应用版本（如 3.2.1） |

**示例请求：**

```bash
curl "http://localhost:8080/api/v1/configs/550e8400-e29b-41d4-a716-446655440000/production?app_key=your_app_key&package_name=com.example.app&device_id=device_123&device_brand=Xiaomi&device_model=Redmi+K80&device_os=Android&device_os_version=14"
```

**成功响应：**

```json
{
  "code": 0,
  "data": {
    "configs": {
      "max_retry": {
        "type": "number",
        "value": 5
      },
      "timeout_ms": {
        "type": "number",
        "value": 3000
      },
      "enable_cache": {
        "type": "boolean",
        "value": true
      }
    },
    "version": 1
  }
}
```

**错误响应（App Key 无效）：**

```json
{
  "code": 401,
  "error": "invalid app_key or package_name"
}
```

---

### 10.2 获取配置组合配置

**GET** `/configs/{project_id}/{environment}/{group_code}`

**不需要认证**（使用 App Key 验证）

**路径参数：**

| 参数 | 类型 | 说明 |
|------|------|------|
| project_id | uuid | 项目ID |
| environment | string | 环境 |
| group_code | string | 配置组合编码 |

**查询参数：** 同 10.1

**示例请求：**

```bash
curl "http://localhost:8080/api/v1/configs/550e8400-e29b-41d4-a716-446655440000/production/homepage_recommend?app_key=your_app_key&package_name=com.example.app&device_id=device_123&device_brand=Xiaomi"
```

**成功响应：**

```json
{
  "code": 0,
  "data": {
    "config_group": "homepage_recommend",
    "configs": {
      "max_retry": {
        "type": "number",
        "value": 5
      },
      "timeout_ms": {
        "type": "number",
        "value": 3000
      }
    },
    "experiment": {
      "id": "exp_001",
      "variant_id": "var_b"
    },
    "version": 1
  }
}
```

**说明：**
- 如果该配置组合有运行中的 AB 实验，会返回 `experiment` 字段
- `experiment.variant_id` 表示当前设备命中的变体ID

---

## 11. WebSocket推送

### 11.1 配置变更推送

**WebSocket** `ws://your-domain:8080/api/v1/ws/configs/{project_id}/{environment}`

**连接参数：**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| token | string | 是 | JWT Token（也支持 `Authorization: Bearer` 请求头） |

**鉴权与连接约束：**

- 需要已登录用户，且具备 `config_item:read` 或 `project:read` 权限
- 需要修改密码的用户会被拒绝（`code: PASSWORD_CHANGE_REQUIRED`）
- 校验 `project_id` 对应项目存在
- 服务端每 54 秒发送 Ping，心跳读取超时为 60 秒
- 多副本部署时通过 Redis Pub/Sub 同步事件；Redis 不可用时仅当前实例内推送
- 仅支持 `YANHUANG_SERVER_ALLOWED_ORIGINS` 允许的来源（不含 Origin 的非浏览器客户端放行）

**示例连接：**

```javascript
const ws = new WebSocket(
  'ws://localhost:8080/api/v1/ws/configs/550e8400-e29b-41d4-a716-446655440000/production?token=your_jwt_token'
);

ws.onmessage = function(event) {
  const data = JSON.parse(event.data);
  console.log('Config updated:', data);
};
```

**推送消息格式：**

```json
{
  "type": "config_updated",
  "project_id": "550e8400-e29b-41d4-a716-446655440000",
  "environment": "",
  "config_group": "homepage_recommend",
  "version": 43,
  "changed_keys": ["max_retry", "timeout_ms"],
  "timestamp": "2026-06-01T13:00:00Z"
}
```

**说明：** `environment` 为空表示广播到该项目全部环境订阅连接。

---

## 12. 审计日志

### 12.1 获取审计日志列表

**GET** `/audit-logs`

**需要认证：** 是（`audit_log:read` 权限）

**查询参数：**

| 参数 | 类型 | 说明 |
|------|------|------|
| page | int | 页码，默认 1 |
| page_size | int | 每页数量，默认 20，最大 100 |
| actor_id | uuid | 按操作人筛选 |
| resource_type | string | 按资源类型筛选（需同时提供 `resource_id`） |
| resource_id | uuid | 按资源 ID 筛选（需同时提供 `resource_type`） |

**说明：** 服务端自动记录已认证用户的写操作与登录成功事件。

---

### 12.2 获取审计日志详情

**GET** `/audit-logs/{id}`

**需要认证：** 是（`audit_log:read` 权限）

---

## 13. 概览统计

### 13.1 工作台概览

**GET** `/stats/overview`

**需要认证：** 是

**成功响应：**

```json
{
  "code": 0,
  "data": {
    "projects": 3,
    "pending_approvals": 2,
    "running_experiments": 1
  }
}
```

### 13.2 健康检查

**GET** `/health`（不在 `/api/v1` 前缀下）

返回数据库与 Redis 健康状态；Redis 未启用时返回 `"redis": "disabled"`。任一启用依赖异常时返回 HTTP 503。

---

## 14. 设备注册、存活指标与埋点上报

### 14.1 合规性说明

- 设备注册与埋点上报必须由客户端在获得用户明确授权后调用；服务端不依据配置请求自动创建设备记录。
- `consent=true` 仅表示已记录授权状态。撤销授权后，后端应停止采集新事件，并按数据保留策略删除或匿名化既有数据。
- 设备 `device_id` 应优先使用可重置的应用内伪匿名标识；服务端不额外存储客户端原始 IP 或 User-Agent。
- 单个埋点 KV value 默认上限为 10 MiB；批量事件默认上限 100 条，单事件属性默认上限 100 个，可由服务端环境变量调整。
- `device_events` 按 UTC 日期 RANGE 分区，事件表包含复合索引，支持按设备、事件名和时间范围查询；服务端后台任务会补建分区并按保留期删除过期分区。

### 14.2 注册设备

**POST** `/device/{project_id}/{environment}/register`

**不需要 JWT 认证**（使用 `app_key` 与 `package_name` 校验）

**请求体：**

```json
{
  "app_key": "string（必填）",
  "package_name": "string（必填）",
  "device_id": "string（必填，最长128字符）",
  "brand": "string（选填）",
  "model": "string（选填）",
  "os": "string（选填）",
  "os_version": "string（选填）",
  "app_version": "string（选填）",
  "consent": true
}
```

**成功响应：**

```json
{
  "code": 0,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440001",
    "project_id": "550e8400-e29b-41d4-a716-446655440000",
    "environment": "production",
    "device_id": "device_123",
    "app_id": "550e8400-e29b-41d4-a716-446655440002",
    "status": "registered",
    "consent_granted": true,
    "first_seen_at": "2026-12-28T10:00:00Z",
    "last_seen_at": "2026-12-28T10:00:00Z",
    "event_count": 0,
    "online": true
  }
}
```

**常见错误：**

| HTTP | 说明 |
| --- | --- |
| 401 | `app_key` 与 `package_name` 不匹配或应用已禁用 |
| 403 | `consent=false`，或设备已被管理员禁用 |
| 400 | 必填字段缺失或字段长度超限 |

### 14.3 设备心跳

**POST** `/device/{project_id}/{environment}/heartbeat`

**请求体：**

```json
{
  "app_key": "string（必填）",
  "package_name": "string（必填）",
  "device_id": "string（必填）"
}
```

服务端更新 `last_seen_at` 与在线状态。未注册设备返回 404 `DEVICE_NOT_REGISTERED`；已禁用、已删除或未授权设备返回 403。

### 14.4 批量上报埋点

**POST** `/device/{project_id}/{environment}/events`

**请求体：**

```json
{
  "app_key": "string（必填）",
  "package_name": "string（必填）",
  "device_id": "string（必填）",
  "app_version": "string（选填）",
  "events": [
    {
      "event_id": "event_001（选填，用于幂等去重）",
      "event_name": "checkout.completed",
      "event_time": "2026-12-28T10:00:00Z",
      "properties": {
        "order_amount": 99.9,
        "currency": "CNY",
        "items": ["sku_1", "sku_2"]
      }
    }
  ]
}
```

**规则：**

- `event_name` 匹配 `[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}`。
- `event_time` 支持 RFC3339/RFC3339Nano；缺失时使用服务端当前时间。
- `properties` 为 KV 对象；单个 value 序列化后默认不得超过 10 MiB。
- 单次请求默认不得超过 100 条事件。
- 重复 `event_id + event_time` 会按幂等方式忽略。

**成功响应：**

```json
{
  "code": 0,
  "data": {
    "accepted": 1,
    "duplicate": 0
  }
}
```

**常见错误：**

| HTTP | 说明 |
| --- | --- |
| 401 | App Key 与包名校验失败 |
| 403 | 设备未授权、已禁用或已删除 |
| 404 | 设备未注册 |
| 413 | 单个 KV value 超过限制 |
| 429 | 批量事件数量超过限制 |

### 14.5 设备列表

**GET** `/devices`

**需要认证：** 是（`device:read` 权限）

**查询参数：**

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| project_id | uuid | 必填，项目ID |
| environment | string | 选填 |
| app_id | uuid | 选填 |
| status | string | `registered` 或 `disabled` |
| device_id | string | 精确匹配 |
| q | string | 品牌/型号/系统/设备ID模糊搜索 |
| online | bool | `true` 时仅查询在线设备 |
| created_from / created_to | RFC3339 | 注册时间范围 |
| last_seen_from / last_seen_to | RFC3339 | 最后上报时间范围 |
| page / page_size | int | 分页参数，默认 1/20，最大 100 |

响应中的 `online` 根据 `YANHUANG_TELEMETRY_ONLINE_THRESHOLD_MINUTES` 动态计算。

### 14.6 设备指标

**GET** `/devices/stats`

**需要认证：** 是（`device:read` 权限）

**查询参数：**

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| project_id | uuid | 必填 |
| environment | string | 选填 |

**成功响应：**

```json
{
  "code": 0,
  "data": {
    "project_id": "550e8400-e29b-41d4-a716-446655440000",
    "environment": "production",
    "total_registered": 1200,
    "online_devices": 300,
    "survival_rate": 25.0,
    "active_1d": 720,
    "active_7d": 910,
    "active_30d": 1050,
    "new_devices_7d": 160,
    "events_24h": 52300,
    "online_threshold_minutes": 5,
    "generated_at": "2026-12-28T10:00:00Z"
  }
}
```

指标口径：

- `survival_rate`：最近 `online_threshold_minutes` 分钟内有心跳/上报的已注册设备数 ÷ 已注册设备总数 × 100。
- `active_1d` / `active_7d` / `active_30d`：对应窗口内 `last_seen_at` 命中过的已注册设备数。
- `new_devices_7d`：最近 7 天完成设备注册的数量。
- `events_24h`：最近 24 小时成功写入的埋点事件数（重复忽略事件不计入）。

### 14.7 设备事件查询

**GET** `/device-events`

**需要认证：** 是（`device_event:read` 权限）

出于隐私最小化，列表响应不包含 KV `payload` 内容，仅返回事件元数据和大小。

**查询参数：**

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| project_id | uuid | 必填 |
| environment | string | 选填 |
| device_id | string | 选填 |
| event_name | string | 选填 |
| start_time / end_time | RFC3339 | 默认最近 24 小时，最大 30 天 |
| before_time / before_id | RFC3339/uuid | 游标分页 |
| limit | int | 默认 50，最大 100 |

**成功响应：**

```json
{
  "code": 0,
  "data": {
    "items": [
      {
        "id": "event-row-uuid",
        "event_id": "event_001",
        "project_id": "550e8400-e29b-41d4-a716-446655440000",
        "environment": "production",
        "device_id": "device_123",
        "event_name": "checkout.completed",
        "event_time": "2026-12-28T10:00:00Z",
        "payload_bytes": 128,
        "ingested_at": "2026-12-28T10:00:01Z"
      }
    ],
    "has_more": true,
    "start_time": "2026-12-27T10:00:00Z",
    "end_time": "2026-12-28T10:00:00Z"
  }
}
```

### 14.8 管理设备状态

**POST** `/devices/{id}/status`

**需要认证：** 是（`device:update` 权限）

```json
{ "status": "disabled" }
```

可选值：`registered`、`disabled`。禁用后设备不能心跳、上报事件或接收新配置记录。

### 14.9 删除设备

**DELETE** `/devices/{id}`

**需要认证：** 是（`device:delete` 权限）

| 查询参数 | 说明 |
| --- | --- |
| hard | 可选；`true` 时物理删除设备及全部埋点事件，用于数据删除请求 |

---

## 15. 环境实体、发布归档与跨环境同步

### 15.1 环境 CRUD

权限：`environment:read/create/update/delete`

| 端点 | 方法 | 说明 |
| --- | --- | --- |
| `/projects/{project_id}/environments` | GET/POST | 查询/创建项目环境 |
| `/environments/{environment_id}` | GET/PUT/DELETE | 查询/更新/删除环境 |

```json
{
  "code": "production",
  "name": "生产环境",
  "description": "面向正式用户",
  "sort": 100,
  "is_default": false,
  "status": "active"
}
```

环境删除采用软删除。默认环境禁止删除，避免客户端配置请求丢失必要环境入口。

### 15.2 配置项发布与归档

| 端点 | 方法 | 权限 |
| --- | --- | --- |
| `/config-items/{id}/publish` | POST | `config_item:publish` |
| `/config-items/{id}/archive` | POST | `config_item:archive` |

发布动作会生成 `change_type=release` 的配置版本；归档动作将配置项状态切换为 `archived`，后续配置接口不再下发。

### 15.3 跨环境同步

**POST** `/projects/{project_id}/environments/sync`

权限：`environment:sync`

```json
{
  "source_environment": "staging",
  "target_environment": "production",
  "config_item_ids": ["可选，仅同步指定配置项"]
}
```

同步会复制源环境放量策略关联的配置项默认值、约束和策略到目标环境，并生成审计与通知事件。该操作在单个数据库事务内完成。

## 16. IP 地理定向与 IP 地址组

### 16.1 数据源

服务端通过 MaxMind GeoLite2/GeoIP2 离线 `.mmdb` 文件解析客户端 IP：

```bash
YANHUANG_GEOIP_DATABASE_PATH=/etc/yanhuang/geoip.mmdb
YANHUANG_GEOIP_CACHE_TTL=300
```

数据库文件不提交仓库。文件缺失或解析失败时：

- 仍支持精确 IP、CIDR 和 IP 地址组匹配
- `ip_country/ip_province/ip_city` 条件不匹配，不会回退到第三方 API
- 解析结果按 IP 缓存，默认 TTL 300 秒

### 16.2 IP 地址组管理

权限：`ip_group:read/create/update/delete`

| 端点 | 方法 |
| --- | --- |
| `/projects/{project_id}/ip-groups` | GET/POST |
| `/ip-groups/{group_id}` | GET/PUT/DELETE |

```json
{
  "code": "office",
  "name": "办公网",
  "description": "公司出口 IP",
  "addresses": [
    {"cidr": "203.0.113.0/24", "comment": "主出口"},
    {"cidr": "2001:db8::1", "comment": "IPv6 单地址"}
  ]
}
```

`addresses[].cidr` 支持单 IP、IPv4 CIDR 与 IPv6 CIDR；单 IP 会自动归一化为 `/32` 或 `/128`。

### 16.3 策略条件维度

放量策略和实验定向支持：

| dimension | 匹配值 |
| --- | --- |
| `ip_country` | MaxMind ISO Code，如 `CN` |
| `ip_province` | MaxMind 省/州名称 |
| `ip_city` | MaxMind 城市名称 |
| `ip_group` | IP 地址组 code |

白名单新增类型：

- `ip`：精确 IP
- `ip_cidr`：CIDR 范围
- `ip_group`：IP 地址组

## 17. 审批规则、超时与通知渠道

### 17.1 审批规则

权限：`approval_rule:read/create/update/delete`

| 端点 | 方法 |
| --- | --- |
| `/projects/{project_id}/approval-rules` | GET/POST |
| `/approval-rules/{rule_id}` | GET/PUT/DELETE |

```json
{
  "name": "生产配置双人并行审批",
  "type": "config_publish",
  "environment": "production",
  "priority": "high",
  "mode": "parallel",
  "timeout_seconds": 86400,
  "timeout_action": "auto_reject",
  "notify_channel_ids": ["channel-uuid"],
  "steps": [
    {"order": 1, "role_code": "config_manager", "required": true},
    {"order": 2, "approver_id": "user-uuid", "required": true}
  ]
}
```

支持：

- `serial`：所有必须节点按顺序审批
- `parallel`：所有必须节点均审批，不要求固定顺序
- `any`：任一有效审批人通过后立即完成
- `auto_approve`、`auto_reject`、`hold`：超时动作

### 17.2 通知渠道

权限：`notification:read/create/update/delete/test`

| 端点 | 方法 |
| --- | --- |
| `/projects/{project_id}/notification-channels` | GET/POST |
| `/notification-channels/{channel_id}` | GET/PUT/DELETE |
| `/notification-channels/{channel_id}/test` | POST |

支持类型：

| type | 配置示例 |
| --- | --- |
| `webhook` | `{"url":"https://...","token":"可选","signing_secret":"可选 HMAC-SHA256"}` |
| `email` | `{"host":"smtp.example.com","port":587,"username":"...","password":"...","to":"a@..."}` |
| `dingtalk` | `{"webhook":"https://...","secret":"可选签名密钥"}` |
| `feishu` | `{"webhook":"https://..."}` |
| `wecom` | `{"webhook":"https://..."}` |

所有 Secret 使用 AES-GCM 加密写入数据库，API 响应不返回 `config` 明文。编辑时重新提交配置可轮换密钥。

## 18. 实验指标看板与胜出推荐

### 18.1 客户端上报

**POST** `/metrics/experiments/{experiment_id}/reports`

不需要 JWT，使用 App Key + 包名校验。

```json
{
  "project_id": "uuid",
  "app_key": "...",
  "package_name": "com.example.app",
  "variant_id": "uuid",
  "metric_name": "conversion",
  "value": 1,
  "count": 1,
  "report_id": "可选幂等 ID",
  "reported_at": "2026-12-28T10:00:00Z",
  "metadata": {}
}
```

数据表按 UTC 日分区，`report_id + reported_at` 唯一，适合客户端至少一次投递。

### 18.2 统计看板

**GET** `/experiments/{id}/metrics/dashboard`

权限：`experiment:read`

查询参数：

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| start_time | 7 天前 | RFC3339 |
| end_time | 当前时间 | RFC3339 |
| confidence | 0.95 | 显著性置信水平 |

响应包含每个变体的样本量、均值、标准差、相对变化、P 值和胜出推荐。

统计方法：

- 两组均值差异采用 Welch z 近似检验
- 双侧 P 值通过标准正态分布计算
- 只有达到置信阈值且方向正确的变体才会被推荐
- 实验指标定义 `unit` 使用 `decrease`/`lower` 时按“越低越好”选择胜出变体

## 19. 安全、可观测性与运维接口

### 19.1 Prometheus

**GET** `/metrics`（不在 `/api/v1` 下）

默认开启，可通过 `YANHUANG_OBSERVABILITY_PROMETHEUS_ENABLED=false` 关闭。内置指标包括：

- `yanhuang_http_requests_total{method,route,status}`
- `yanhuang_http_request_duration_seconds`
- `yanhuang_config_requests_total{project_id,environment}`
- `yanhuang_device_events_total`
- `yanhuang_experiment_metric_reports_total`
- `yanhuang_websocket_clients`

### 19.2 2FA TOTP

用户认证后可调用：

- `POST /me/2fa/setup`：生成 Secret 和 `otpauth://` 注册链接
- `POST /me/2fa/enable`：输入验证器 6 位码后启用
- `DELETE /me/2fa`：输入当前登录密码后关闭

启用后登录流程：

1. `POST /auth/login` 返回 `requires_two_factor=true` 和 `challenge_id`
2. `POST /auth/login/totp` 提交 `challenge_id + code`
3. 校验成功后返回 JWT

TOTP Secret 使用服务端加密密钥保护，不通过 API 返回。

### 19.3 多租户项目归属校验

除全局管理接口外，项目级资源访问同时要求：

1. 用户拥有全局或对应项目的角色权限
2. 请求路径/响应对象的 `project_id` 与用户授权项目一致

涉及资源：项目、配置组合、配置项、策略、实验、审批单、应用、环境、IP 地址组、审批规则、通知渠道、设备与埋点事件。

### 19.4 敏感配置加密

必须配置：

```bash
YANHUANG_SECURITY_ENCRYPTION_KEY='<32 字节密钥的 base64 编码>'
```

用于加密通知渠道配置、TOTP Secret 与应用 AppSecret。旧明文 AppSecret 在认证流程中保持兼容；创建或轮换密钥后会自动转为密文存储。

## 20. 子用户与自定义角色权限

### 20.1 权限与角色目录

| 端点 | 方法 | 权限 | 说明 |
| --- | --- | --- | --- |
| `/permissions` | GET | `role:read` | 返回可分配的资源/操作权限 |
| `/roles` | GET | `role:read` | 返回系统角色和自定义角色及其权限 |
| `/roles` | POST | `role:create` | 创建自定义角色 |
| `/roles/{id}` | PUT | `role:update` | 更新自定义角色权限 |
| `/roles/{id}` | DELETE | `role:delete` | 删除自定义角色 |

请求示例：

```json
{
  "name": "实验观察员",
  "code": "experiment_viewer",
  "description": "只查看实验和设备指标",
  "permissions": [
    "project:read",
    "experiment:read",
    "device:read",
    "device_event:read"
  ]
}
```

限制：

- `super_admin`、`admin`、`config_manager`、`developer`、`auditor`、`viewer` 为系统角色，不可编辑或删除。
- 非超级管理员不能授予通配权限，也不能授予自己未持有的权限。
- 不能通过批量分配移除最后一个全局 `super_admin`。

### 20.2 批量分配子用户角色

**PUT** `/users/{user_id}/roles`

权限：`user:manage`

```json
{
  "assignments": [
    {
      "role_id": "role-uuid",
      "project_id": "project-uuid"
    },
    {
      "role_id": "auditor-role-uuid"
    }
  ]
}
```

- `project_id` 存在：只授予该项目的角色权限。
- `project_id` 缺失：授予全局角色。
- 接口采用全量替换语义，提交前应在管理端展示当前全局/项目角色。

管理端“子用户权限”页面会同时管理子用户、项目角色和自定义角色权限集。

## 附录

### A. 环境类型

| 代号 | 说明 |
|------|------|
| dev | 开发环境 |
| staging | 预发布环境 |
| production | 生产环境 |

### B. 配置项类型

| 类型 | 说明 | 示例值 |
|------|------|--------|
| number | 数值型 | 3, 3.14, 100 |
| string | 字符串型 | "hello", "enabled" |
| boolean | 布尔型 | true, false |

### C. 版本变更类型

| 类型 | 说明 |
|------|------|
| create | 创建 |
| update | 更新 |
| rollback | 回滚 |
| ab_switch | AB实验切换 |

### D. 审批单类型

| 类型 | 说明 |
|------|------|
| config_publish | 配置发布 |
| config_rollback | 配置回滚 |
| experiment_start | 实验启动 |
| experiment_stop | 实验停止 |
| strategy_change | 策略变更 |

### E. 审批单状态

| 状态 | 说明 |
|------|------|
| pending | 待审批 |
| approved | 已通过 |
| rejected | 已驳回 |
| completed | 已完成 |
| cancelled | 已撤回 |

### F. 实验状态

| 状态 | 说明 |
|------|------|
| draft | 草稿 |
| pending_review | 待审核 |
| ready | 就绪 |
| running | 运行中 |
| paused | 已暂停 |
| concluded | 已结束 |
| terminated | 已终止
---

## 21. 受控 SQL 分析与数据导出

权限：`analytics:read`。

### 21.1 SQL 查询

```http
POST /api/v1/analytics/sql/query
Content-Type: application/json

{
  "sql": "SELECT manufacturer, COUNT(*) AS devices FROM devices GROUP BY manufacturer",
  "limit": 100
}
```

服务端限制：

- 只允许单条 `SELECT`。
- 通过 PostgreSQL AST 解析，拒绝 DML、DDL、COPY、锁、事务和 `SELECT INTO`。
- 只允许查询分析表白名单。
- 拒绝 `pg_*`、大对象、外部查询等危险函数。
- 强制行数上限、语句超时和只读事务。
- 结果按 SQL 与 limit 哈希短期缓存。

### 21.2 漏斗

```http
POST /api/v1/analytics/funnels

{
  "project_id": "uuid",
  "environment": "production",
  "start_time": "2026-12-22T00:00:00Z",
  "end_time": "2026-12-29T00:00:00Z",
  "window_hours": 24,
  "steps": [
    {"event_name": "demo_view_product"},
    {"event_name": "demo_add_cart"},
    {"event_name": "demo_checkout_completed", "property_key": "currency", "property_value": "CNY"}
  ]
}
```

### 21.3 留存

```http
POST /api/v1/analytics/retention

{
  "project_id": "uuid",
  "environment": "production",
  "start_time": "2026-12-01T00:00:00Z",
  "end_time": "2026-12-29T00:00:00Z",
  "windows": [1, 3, 7, 14, 30]
}
```

### 21.4 事件属性

```http
POST /api/v1/analytics/event-properties

{
  "project_id": "uuid",
  "environment": "production",
  "event_name": "demo_checkout_completed",
  "property_key": "currency",
  "start_time": "2026-12-22T00:00:00Z",
  "end_time": "2026-12-29T00:00:00Z",
  "limit": 20
}
```

### 21.5 CSV 导出

```http
POST /api/v1/analytics/exports?format=csv

{
  "project_id": "uuid",
  "environment": "production",
  "table_name": "device_events",
  "columns": ["event_id", "device_id", "event_name", "event_time", "payload"],
  "filters": {"event_name": "demo_checkout_completed"},
  "start_time": "2026-12-22T00:00:00Z",
  "end_time": "2026-12-29T00:00:00Z",
  "limit": 1000
}
```

不带 `format=csv` 时返回 JSON。导出表与字段均使用服务端白名单。

---

## 22. 跨环境同步冲突预览与回滚

### 22.1 同步预览

```http
POST /api/v1/projects/{project_id}/environments/sync/preview

{
  "source_environment": "staging",
  "target_environment": "production"
}
```

返回：

```json
{
  "source_environment": "staging",
  "target_environment": "production",
  "summary": {"total": 8, "created": 1, "updated": 4, "unchanged": 1, "conflict": 2},
  "conflicts": [],
  "configs": [],
  "strategies": []
}
```

### 22.2 应用同步

```http
POST /api/v1/projects/{project_id}/environments/sync

{
  "source_environment": "staging",
  "target_environment": "production",
  "force": false
}
```

存在冲突时返回 `409 Conflict`，错误信息包含冲突资源 JSON。`force=true` 才会覆盖目标环境。成功返回 `sync_id`。

### 22.3 查询同步记录

```http
GET /api/v1/projects/{project_id}/environments/sync-records?page=1&page_size=20
```

### 22.4 回滚

```http
POST /api/v1/environments/sync-records/{sync_id}/rollback
```

回滚恢复同步前的配置版本与策略快照，并删除本次新增的配置项/策略。

---

## 23. 设备标识重置与匿名化

权限：`device:manage`。

### 23.1 重置设备标识

```http
POST /api/v1/devices/{device_record_id}/identifier/reset

{
  "device_id": "new-app-owned-id"
}
```

`device_id` 可省略，服务端生成新 UUID。历史事件仍保留原标识，避免错误归因。

### 23.2 匿名化设备

```http
POST /api/v1/devices/{device_record_id}/anonymize
```

服务端在一个事务内：

- 将设备和历史事件/实验指标关联迁移到随机匿名标识；
- 清除厂商、品牌、型号、系统版本、ROM 和应用版本；
- 将设备状态设为 `disabled`，清除最后在线时间和授权状态；
- 从事件属性与指标 metadata 删除常见的 `user_id`、`account_id`、`email`、`phone`。

---

## 24. 审批模板市场与字段级变更审查

### 24.1 模板列表

```http
GET /api/v1/approval-templates?page=1&page_size=20&search=生产
```

### 24.2 创建模板

```http
POST /api/v1/approval-templates

{
  "name": "生产双人串行审批",
  "code": "production_two_person_custom",
  "category": "发布管理",
  "approval_type": "config_publish",
  "environment": "*",
  "priority": "high",
  "mode": "serial",
  "timeout_seconds": 86400,
  "timeout_action": "hold",
  "definition": {
    "steps": [
      {"order": 1, "role_code": "config_manager", "required": true},
      {"order": 2, "role_code": "super_admin", "required": true}
    ]
  }
}
```

### 24.3 安装到项目

```http
POST /api/v1/projects/{project_id}/approval-templates/{template_id}/install
```

安装会在当前项目创建普通审批规则，后续可独立编辑。

### 24.4 字段级变更审查

```http
GET /api/v1/approvals/{ticket_id}/field-diff
```

返回按字段名排序的 `before`、`after` 与 `kind`（added/removed/changed）列表，供审批人逐项审查，避免只比较最终 JSON。

---

## 25. 运营工作台

### 25.1 汇总指标

```http
GET /api/v1/dashboard/summary
```

返回项目数、待审批数、运行实验数、设备总量、在线设备、存活率、活跃设备、新增设备、24 小时事件量和生成时间。

### 25.2 平台动态

```http
GET /api/v1/dashboard/activity?limit=20
```

返回当前用户待审批事项和最近平台审计动态。

---

## 26. AI 助手、模型与成本配额

AI 默认关闭。启用后所有调用写入 `ai_usage_logs`，用于成本统计和审计。

### 26.1 状态

```http
GET /api/v1/ai/status
```

### 26.2 模型配置

```http
GET    /api/v1/ai-models
POST   /api/v1/ai-models
PUT    /api/v1/ai-models/{id}
DELETE /api/v1/ai-models/{id}
POST   /api/v1/ai-models/{id}/test
```

API Key 加密存储且只写不读；测试接口发送固定探活请求。

### 26.3 两段式 NL2SQL

```http
POST /api/v1/ai/nl2sql/generate
{
  "project_id": "uuid",
  "environment": "production",
  "question": "最近7天小米机型支付失败事件按系统版本分布"
}
```

返回 SQL 提案、解释、clarify 或 blocked 原因，不执行查询。

```http
POST /api/v1/ai/nl2sql/execute
{
  "project_id": "uuid",
  "environment": "production",
  "question": "...",
  "sql": "SELECT ... WHERE project_id = {project_id} ... LIMIT 100",
  "explanation": "..."
}
```

服务端替换 `{project_id}` 为当前项目 UUID，并再次执行占位符、只读、表白名单、时间范围、LIMIT 和反注入校验。

### 26.4 S2/S3/S4

```http
POST /api/v1/ai/experiments/{experiment_id}/insight
POST /api/v1/ai/approvals/{ticket_id}/summary
POST /api/v1/ai/config/proposal
```

返回 Markdown 或 JSON 提案；前端 Markdown 必须经 DOMPurify 清洗后渲染。Provider 不可用时实验解读和审批摘要返回本地规则降级内容。

### 26.5 成本与配额

```http
GET /api/v1/ai/usage?days=30&project_id=uuid
GET /api/v1/ai/quotas
PUT /api/v1/ai/quotas
```

配额作用域为 `global` 或 `project`，支持每日/每月 Token 上限。未配置时使用环境变量默认预算。

### 26.6 Golden Set 与巡检

```http
POST /api/v1/ai/golden-eval
GET  /api/v1/ai/inspection/alerts
POST /api/v1/ai/inspection/run
```

Golden set 包含 24 条自然语言→期望 SQL，用于回归校验。巡检按项目指纹去重，静默窗口内不重复通知。

### 26.7 Agent 流式对话

```http
POST /api/v1/ai/agent/chat/stream
Accept: text/event-stream
Content-Type: application/json

{
  "project_id": "uuid（可选，传入时绑定项目上下文）",
  "messages": [
    {"role": "user", "content": "这个项目目前有哪些实验？"}
  ]
}
```

响应为 SSE 事件流：

```text
event: token
data: {"delta":"文本片段"}

event: done
data: {"reply":"完整回答","model":"...","total_tokens":123,"tools":[]}

event: error
data: {"error":"错误原因"}
```

服务端注入项目概览、环境、应用、配置组、实验、待审批数量、设备总量和在线数等上下文。响应头包含 `X-Accel-Buffering: no` 避免 Nginx 缓冲。
