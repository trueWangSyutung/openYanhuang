# 炎黄云配置平台 - API 接口文档

> 版本：v1.1  
> 更新时间：2026-12-28  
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