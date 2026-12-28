# 炎黄 · 开源云配置平台 — 产品需求文档 (PRD)

> **文档版本**：v1.0
> **最后更新**：2026-06-02
> **文档状态**：初稿
> **项目代号**：炎黄 (YanHuang)

> **实现状态说明（2026-12-28）**：本 PRD 包含 MVP 之后的规划能力。当前已实现配置管理、放量策略、AB 实验与指标看板、审批规则/超时/多渠道通知、设备注册与埋点、MaxMind IP 地理定向、环境实体与跨环境同步、多租户项目归属校验、TOTP 2FA、AES-GCM Secret 加密、Prometheus/OpenTelemetry 和 Kubernetes 前后端清单。已实现能力、边界与限制见 [README.md](README.md) 的“实现状态与限制”，协议见 [docs/API.md](docs/API.md)，部署见 [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md)。管理端 API 位于 `/api/v1/...`（无 `/admin` 前缀），健康检查为 `GET /health`，Prometheus 为 `GET /metrics`，WebSocket 路径为 `/api/v1/ws/configs/{project_id}/{environment}`，当前管理端实现语言仍为 JavaScript + React 18 + Ant Design 5。

---

## 目录

1. [产品概述](#1-产品概述)
2. [核心术语表](#2-核心术语表)
3. [用户角色与权限模型](#3-用户角色与权限模型)
4. [功能模块总览](#4-功能模块总览)
5. [模块一：配置管理](#5-模块一配置管理)
6. [模块二：配置组合](#6-模块二配置组合)
7. [模块三：放量策略](#7-模块三放量策略)
8. [模块四：AB 测试](#8-模块四ab-测试)
9. [模块五：审批工作流](#9-模块五审批工作流)
10. [模块六：客户端 SDK 与 API](#10-模块六客户端-sdk-与-api)
11. [模块七：管理后台 UI](#11-模块七管理后台-ui)
12. [非功能性需求](#12-非功能性需求)
13. [技术架构概要](#13-技术架构概要)
14. [数据模型设计](#14-数据模型设计)
15. [里程碑与版本规划](#15-里程碑与版本规划)
16. [开放源码协议](#16-开放源码协议)
17. [附录](#17-附录)

---

## 1. 产品概述

### 1.1 产品定位

**炎黄**是一套开源的云配置（云控）管理平台，面向需要对线上应用/设备进行远程配置管理的团队。平台支持基础类型配置下发、按设备品牌与 IP 地理维度的精细化放量、多组 AB 实验，并内置完整的权限管控与审批流，保障配置变更的安全性与可追溯性。

### 1.2 目标用户

| 角色 | 典型场景 |
|---|---|
| 产品经理 | 通过 AB 测试验证不同配置策略对业务指标的影响 |
| 后端/客户端开发 | 将配置项接入 SDK，实现无需发版的动态行为调整 |
| QA / 测试工程师 | 审核配置变更，控制灰度放量节奏 |
| 运维 / SRE | 监控配置下发状态，处理回滚与紧急开关 |
| 团队负责人 | 审批高风险配置变更 |

### 1.3 产品目标

| 目标 | 衡量标准 |
|---|---|
| 配置变更实时生效 | 端到端延迟 P99 ≤ 3s |
| 精细化放量 | 支持按设备品牌、IP 地理区域、用户分群等维度定向下发 |
| 安全合规 | 所有变更可审计，高危操作强制审批 |
| 高可用 | 平台可用性 ≥ 99.95%，客户端本地缓存兜底 |
| 易接入 | SDK 接入 ≤ 30 行代码，文档覆盖率 ≥ 90% |

### 1.4 开源策略

- **协议** MIT License
- **代码托管**：GitHub 主仓库 + Gitee 镜像
- **社区运营**：Discord / 微信群 + GitHub Discussions
- **商业模式预留**：企业版提供 SSO/LDAP 集成、审计日志高级导出、SLA 保障（不在本 PRD 范围内）

---

## 2. 核心术语表

| 术语 | 定义 |
|---|---|
| **配置项 (Config Item)** | 最小粒度的配置单元，包含 key、类型、值、描述等属性。支持三种基础类型：数值型 (Number)、字符串型 (String)、布尔型 (Boolean) |
| **配置组合 (Config Group)** | 一组配置项的逻辑集合，对应一个业务场景或功能模块。一个配置组合下包含多个配置项 |
| **配置版本 (Config Version)** | 配置项/组合每次变更产生的历史快照，支持回滚 |
| **放量策略 (Release Strategy)** | 控制配置生效范围的规则集合，基于设备类型、IP 地址组等维度 |
| **IP 地址组 (IP Region Group)** | 根据请求来源 IP 反查地理归属（国家/省/市），按区域划分的分组 |
| **设备类型 (Device Profile)** | 根据设备品牌 (Brand)、型号 (Model)、操作系统等信息划分的设备分组 |
| **AB 测试 (Experiment)** | 将流量按比例分配至多个配置变体 (Variant)，用于对比实验效果 |
| **变体 (Variant)** | AB 测试中的一组配置值，实验可包含 2~N 个变体 |
| **审批流 (Approval Workflow)** | 配置变更发布前必须经过指定审批人审核通过的流程 |
| **环境 (Environment)** | 配置的作用域，如 dev / staging / production |

---

## 3. 用户角色与权限模型

### 3.1 角色定义

| 角色 | 代号 | 典型权限 |
|---|---|---|
| **超级管理员** | `super_admin` | 全部权限，包括用户管理、系统设置 |
| **管理员** | `admin` | 用户角色分配、全局配置管理、审批规则设置 |
| **配置管理员** | `config_manager` | 创建/编辑/删除配置项与组合，发起发布审批 |
| **开发人员** | `developer` | 创建/编辑配置项（需审批后发布），查看配置 |
| **审核人员** | `auditor` | 审批配置变更，查看审计日志，不可编辑配置 |
| **观察者** | `viewer` | 只读权限，可查看配置、实验数据、日志 |

### 3.2 权限模型

采用 **RBAC (Role-Based Access Control)** 模型，支持：

```
用户 (User) ──N:N──> 角色 (Role) ──N:N──> 权限 (Permission)
```

#### 权限粒度

```
permission = resource:action

示例：
config_item:create
config_item:read
config_item:update
config_item:delete
config_item:publish        # 发布（触发审批）
config_item:rollback       # 回滚
config_group:*
experiment:manage
experiment:read_result
approval:approve
approval:reject
user:manage
audit_log:read
```

#### 数据权限范围

| 范围 | 说明 |
|---|---|
| 全局 (Global) | 可操作所有环境/项目下的资源 |
| 项目级 (Project) | 仅可操作指定项目下的资源 |
| 组合级 (Group) | 仅可操作指定配置组合下的资源 |

### 3.3 多租户支持

- 以 **项目 (Project)** 作为一级租户隔离单元
- 用户可加入多个项目，每个项目拥有独立的角色分配
- 项目间数据默认隔离，跨项目引用需显式授权

---

## 4. 功能模块总览

```
┌─────────────────────────────────────────────────────────────┐
│                     炎黄云配置平台                            │
├──────────────┬──────────────┬──────────────┬────────────────┤
│  配置管理     │  放量策略     │  AB 测试      │  审批工作流     │
│              │              │              │                │
│ · 配置项 CRUD │ · 设备品牌定向│ · 实验创建     │ · 审批规则配置  │
│ · 配置组合    │ · IP地理定向  │ · 变体管理     │ · 审批单管理   │
│ · 版本管理    │ · 组合规则    │ · 流量分配     │ · 审批历史     │
│ · 环境管理    │ · 白名单测试  │ · 指标上报     │ · 通知集成     │
├──────────────┴──────────────┴──────────────┴────────────────┤
│                    客户端 SDK & API                           │
│  · REST API  · gRPC  · 多语言 SDK  · 实时推送 (WebSocket)     │
├─────────────────────────────────────────────────────────────┤
│                    管理后台 (Web Console)                      │
│  · 配置编辑器  · 实验看板  · 审批中心  · 审计日志  · 用户管理    │
└─────────────────────────────────────────────────────────────┘
```

---

## 5. 模块一：配置管理

### 5.1 配置项 (Config Item)

#### 5.1.1 数据结构

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `id` | UUID | 自动生成 | 唯一标识 |
| `project_id` | UUID | 是 | 所属项目 |
| `group_id` | UUID | 是 | 所属配置组合 |
| `key` | String | 是 | 配置键名，项目内唯一，格式：`snake_case` |
| `type` | Enum | 是 | `number` / `string` / `boolean` |
| `default_value` | 对应类型 | 是 | 默认值 |
| `description` | String | 是 | 配置说明，≤ 500 字符 |
| `tags` | String[] | 否 | 标签，用于分类检索 |
| `constraints` | Object | 否 | 值约束（见下表） |
| `created_by` | UUID | 是 | 创建者 |
| `updated_at` | Timestamp | 自动 | 最后更新时间 |
| `status` | Enum | 自动 | `draft` / `pending_review` / `published` / `archived` |

#### 值约束 (constraints)

| 类型 | 约束字段 | 示例 |
|---|---|---|
| number | `min`, `max`, `step` | `{"min": 0, "max": 100, "step": 0.1}` |
| string | `max_length`, `pattern`(正则) | `{"max_length": 256, "pattern": "^[a-z_]+$"}` |
| boolean | — | 无额外约束 |

#### 5.1.2 功能要求

| 功能 | 描述 | 优先级 |
|---|---|---|
| 创建配置项 | 表单创建，key 实时校验唯一性 | P0 |
| 编辑配置项 | 修改 value / description / constraints，自动生成新版本 | P0 |
| 删除配置项 | 软删除，已发布的配置项需先下线再删除 | P0 |
| 批量导入 | 支持 JSON / YAML 文件导入多个配置项 | P1 |
| 批量导出 | 导出为 JSON / YAML | P1 |
| 搜索与筛选 | 按 key、tag、状态、创建者筛选 | P0 |
| 版本历史 | 展示配置项所有变更记录，支持 Diff 对比 | P0 |
| 版本回滚 | 选择历史版本一键回滚（触发审批） | P0 |

### 5.2 配置版本管理

#### 版本生命周期

```
draft ──(提交审批)──> pending_review ──(审批通过)──> published
                        │                              │
                        │(审批驳回)                     │(下线)
                        ▼                              ▼
                     rejected                      archived
                                                      │
                                                      │(回滚)
                                                      ▼
                                                  published
```

#### 版本记录

每次 `published` 操作生成一个版本号（递增），记录：

| 字段 | 说明 |
|---|---|
| `version_id` | 版本唯一 ID |
| `version_number` | 递增版本号（如 1, 2, 3…） |
| `config_snapshot` | 该版本完整配置快照 |
| `change_type` | `create` / `update` / `rollback` / `ab_switch` |
| `change_diff` | 与上一版本的差异 |
| `published_by` | 发布者 |
| `published_at` | 发布时间 |
| `approval_id` | 关联的审批单 ID |

### 5.3 环境管理

| 环境 | 代号 | 说明 |
|---|---|---|
| 开发环境 | `dev` | 开发调试用，无需审批即可发布 |
| 预发布环境 | `staging` | 模拟生产，需至少 1 人审批 |
| 生产环境 | `production` | 线上环境，需至少 2 人审批（含管理员） |

- 环境之间配置互相隔离
- 支持从 staging 同步配置至 production（生成审批单）
- 每个环境独立维护版本历史

---

## 6. 模块二：配置组合

### 6.1 定义

配置组合是配置项的逻辑容器，对应一个业务功能或场景。

### 6.2 数据结构

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `id` | UUID | 自动生成 | 唯一标识 |
| `project_id` | UUID | 是 | 所属项目 |
| `name` | String | 是 | 组合名称，如 "首页推荐策略" |
| `code` | String | 是 | 唯一编码，如 `homepage_recommend` |
| `description` | String | 否 | 组合描述 |
| `tags` | String[] | 否 | 标签 |
| `owner_ids` | UUID[] | 是 | 负责人列表 |
| `config_items` | ConfigItem[] | 自动 | 包含的配置项列表 |
| `status` | Enum | 自动 | `active` / `inactive` |
| `created_at` | Timestamp | 自动 | 创建时间 |

### 6.3 功能要求

| 功能 | 描述 | 优先级 |
|---|---|---|
| 创建配置组合 | 填写名称、编码、描述，指定负责人 | P0 |
| 管理配置项 | 在组合内添加/移除配置项 | P0 |
| 组合发布 | 将整个组合下的配置项一起打包发布（生成统一审批单） | P0 |
| 组合回滚 | 回滚整个组合至指定版本 | P1 |
| 组合克隆 | 复制组合及其配置项到新组合 | P2 |
| 组合对比 | 对比两个环境/版本间组合的差异 | P2 |
| 依赖关系 | 标记组合间的依赖关系（如组合 B 依赖组合 A 中的某个配置项） | P2 |

### 6.4 组合与放量的关系

```
配置组合 (Group)
    ├── 配置项 A: key="max_retry", type=number
    ├── 配置项 B: key="timeout_ms", type=number
    └── 配置项 C: key="enable_cache", type=boolean
          │
          ▼
    放量策略 (Release Strategy)
          │
    ┌─────┼─────┐
    ▼     ▼     ▼
  品牌X  品牌Y  全量
  (10%)  (20%)  (70%)
```

- 一个配置组合可以绑定一个或多个放量策略
- 不同放量策略可以为同一配置项指定不同的值

---

## 7. 模块三：放量策略

### 7.1 概述

放量策略决定"哪些设备/用户在什么条件下拿到什么配置值"。

### 7.2 放量维度

#### 7.2.1 设备类型定向 (Device Targeting)

基于客户端 SDK 上报的设备信息进行匹配。

| 匹配维度 | 字段 | 示例 |
|---|---|---|
| 品牌 (Brand) | `device.brand` | `Xiaomi`, `Huawei`, `OPPO`, `Apple` |
| 型号 (Model) | `device.model` | `Redmi K80`, `Mate 60` |
| 操作系统 | `device.os` | `Android 14`, `iOS 18` |
| 操作系统版本范围 | `device.os_version_range` | `>=14.0 && <16.0` |
| 应用版本范围 | `app.version_range` | `>=3.2.0 && <4.0.0` |

**匹配规则**：

```
规则 = [维度1 AND 维度2 AND ...]

示例：
brand IN ["Xiaomi", "Redmi"] AND os = "Android" AND os_version >= 14
```

#### 7.2.2 IP 地址组定向 (IP Region Targeting)

基于请求来源 IP 地址的地理归属进行匹配。

**IP 归属查询**：

- 内置 IP 地理数据库（基于 GeoLite2 或类似开源数据，定期更新）
- 支持自定义 IP 段覆盖（CIDR 格式）
- 支持接入外部 IP 库 API 作为备选

**支持的地理维度**：

| 层级 | 示例 |
|---|---|
| 国家 (Country) | 中国、美国 |
| 省/州 (Province/State) | 北京市、广东省、California |
| 城市 (City) | 深圳市、杭州市 |

**IP 地址组 (IP Region Group)**：

用户可自定义 IP 地址组，将多个地理区域合并为一个逻辑分组：

```
IP 地址组 "华东地区":
  - 上海市
  - 江苏省
  - 浙江省
  - 安徽省

IP 地址组 "一线城市":
  - 北京市
  - 上海市
  - 广州市
  - 深圳市
```

#### 7.2.3 白名单定向 (Whitelist Targeting)

用于内部测试或特殊用户：

| 白名单类型 | 说明 |
|---|---|
| 设备 ID 白名单 | 指定设备 ID 列表 |
| IP 白名单 | 指定 IP / CIDR 列表 |
| 用户 ID 白名单 | 指定用户标识列表 |

### 7.3 放量比例

| 参数 | 说明 |
|---|---|
| `percentage` | 放量比例 0%~100% |
| `hash_key` | 哈希分流的依据字段，默认 `device_id` |
| `hash_salt` | 哈希盐值，避免不同策略间的流量重叠 |

**分流算法**：

```
bucket = CRC32(hash_salt + hash_key) % 100
if bucket < percentage:
    return 新配置
else:
    return 默认配置
```

### 7.4 放量策略数据结构

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `id` | UUID | 自动 | 策略 ID |
| `name` | String | 是 | 策略名称 |
| `project_id` | UUID | 是 | 所属项目 |
| `config_group_id` | UUID | 是 | 关联的配置组合 |
| `environment` | Enum | 是 | 生效环境 |
| `priority` | Int | 是 | 优先级（数字越大越优先），默认 0 |
| `conditions` | Condition[] | 是 | 匹配条件列表（AND 关系） |
| `config_overrides` | Map<key, value> | 是 | 命中时的配置覆盖值 |
| `rollout_percentage` | Int | 否 | 放量比例，默认 100 |
| `hash_salt` | String | 否 | 分流哈希盐值 |
| `whitelist` | Whitelist | 否 | 白名单（优先于放量比例） |
| `enabled` | Boolean | 是 | 是否启用，默认 true |
| `start_time` | Timestamp | 否 | 生效开始时间 |
| `end_time` | Timestamp | 否 | 生效结束时间 |
| `created_by` | UUID | 自动 | 创建者 |
| `created_at` | Timestamp | 自动 | 创建时间 |

### 7.5 策略匹配流程

```
客户端请求
    │
    ▼
① 白名单匹配 ──(命中)──> 返回白名单配置值
    │(未命中)
    ▼
② 按 priority 排序，逐一匹配条件
    │
    ├── 条件1 ──(匹配)──> 放量比例判定 ──(命中)──> 返回策略配置值
    │                                          │(未命中)
    │                                          ▼
    │                                      继续下一策略
    ├── 条件2 ──(匹配)──> ...
    │
    ▼ (无策略命中)
③ 返回配置组合默认值
```

### 7.6 功能要求

| 功能 | 描述 | 优先级 |
|---|---|---|
| 创建放量策略 | 可视化规则编辑器，选择维度并设置匹配值 | P0 |
| 策略优先级排序 | 拖拽调整优先级顺序 | P0 |
| 白名单管理 | 添加/移除白名单设备/IP/用户 | P0 |
| 放量比例调整 | 实时调整放量百分比（无需重新审批） | P0 |
| 策略生效时间 | 设置策略的自动生效与失效时间 | P1 |
| 策略预览 | 模拟输入设备/IP 信息，预览匹配结果 | P1 |
| 策略冲突检测 | 检测同一配置组合下是否存在冲突策略 | P1 |
| 策略日志 | 记录策略变更历史 | P0 |

---

## 8. 模块四：AB 测试

### 8.1 概述

AB 测试允许将流量按比例分配至多个配置变体，用于对比实验效果。

### 8.2 核心概念

```
实验 (Experiment)
    ├── 变体 A (Control)    ── 流量 50%
    │     ├── max_retry = 3
    │     └── timeout_ms = 5000
    ├── 变体 B (Treatment 1) ── 流量 30%
    │     ├── max_retry = 5
    │     └── timeout_ms = 3000
    └── 变体 C (Treatment 2) ── 流量 20%
          ├── max_retry = 10
          └── timeout_ms = 1000
```

### 8.3 实验数据结构

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `id` | UUID | 自动 | 实验 ID |
| `name` | String | 是 | 实验名称 |
| `project_id` | UUID | 是 | 所属项目 |
| `config_group_id` | UUID | 是 | 关联配置组合 |
| `environment` | Enum | 是 | 生效环境 |
| `description` | String | 否 | 实验目的描述 |
| `hypothesis` | String | 否 | 实验假设 |
| `variants` | Variant[] | 是 | 变体列表（≥ 2） |
| `traffic_allocation` | Map<variant_id, Int> | 是 | 流量分配比例（总和 = 100） |
| `targeting` | Condition[] | 否 | 实验定向条件（限制实验人群） |
| `hash_salt` | String | 自动 | 分流哈希盐值（保证用户在同一实验中始终命中同一变体） |
| `status` | Enum | 自动 | 见生命周期 |
| `start_time` | Timestamp | 否 | 计划开始时间 |
| `end_time` | Timestamp | 否 | 计划结束时间 |
| `created_by` | UUID | 自动 | 创建者 |
| `metrics` | Metric[] | 否 | 关联的观测指标 |

### 8.4 变体 (Variant)

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | UUID | 变体 ID |
| `name` | String | 变体名称，如 "对照组"、"方案A" |
| `is_control` | Boolean | 是否为对照组 |
| `config_values` | Map<key, value> | 该变体的配置值集合 |
| `traffic_weight` | Int | 流量权重 |

### 8.5 观测指标 (Metric)

| 字段 | 类型 | 说明 |
|---|---|---|
| `metric_id` | UUID | 指标 ID |
| `name` | String | 指标名称，如 "点击率"、"崩溃率" |
| `type` | Enum | `counter` / `gauge` / `histogram` |
| `unit` | String | 单位 |
| `aggregation` | Enum | `sum` / `avg` / `p50` / `p95` / `p99` |
| `is_primary` | Boolean | 是否为主要观测指标 |

### 8.6 实验生命周期

```
draft ──(提交审批)──> pending_review ──(审批通过)──> ready
                                                       │
                                                       │(到达开始时间 / 手动启动)
                                                       ▼
                                                   running
                                                      │
                                        ┌─────────────┼──────────────┐
                                        │             │              │
                                    (手动暂停)    (到达结束时间)   (手动终止)
                                        ▼             ▼              ▼
                                     paused        concluded      terminated
                                        │             │
                                    (恢复运行)    (选择胜出变体)
                                        │             │
                                        ▼             ▼
                                    running       (变体全量发布)
```

### 8.7 流量分配规则

1. **哈希分流**：`CRC32(hash_salt + device_id) % 100`，确保同一设备在同一实验中始终命中同一变体
2. **正交分层**：多个实验同时运行时，通过不同哈希盐值实现流量正交，避免实验间相互干扰
3. **实验优先级高于放量策略**：当设备同时命中实验和放量策略时，实验变体值优先

### 8.8 实验结果分析

| 功能 | 描述 | 优先级 |
|---|---|---|
| 实时数据看板 | 展示各变体的指标实时数据 | P0 |
| 统计显著性检验 | 自动计算 p-value 和置信区间 | P1 |
| 指标对比图表 | 变体间指标趋势对比折线图 | P0 |
| 胜出推荐 | 基于统计显著性自动推荐胜出变体 | P1 |
| 一键全量发布 | 选择胜出变体，自动全量下发 | P0 |
| 实验报告导出 | 导出实验报告为 PDF / Markdown | P2 |

### 8.9 功能要求汇总

| 功能 | 描述 | 优先级 |
|---|---|---|
| 创建实验 | 可视化创建实验，配置变体和流量分配 | P0 |
| 实验定向 | 限制实验人群（复用放量策略的定向能力） | P0 |
| 启停控制 | 启动、暂停、终止实验 | P0 |
| 多实验并发 | 同一配置组合可同时运行多个互不干扰的实验 | P1 |
| 实验排他 | 标记互斥实验，避免同时命中 | P1 |
| 实验克隆 | 基于已有实验快速创建新实验 | P2 |

---

## 9. 模块五：审批工作流

### 9.1 概述

所有生产环境的配置变更必须经过审批流程。审批规则可按操作类型、环境、配置组合维度灵活配置。

### 9.2 审批规则 (Approval Rule)

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | UUID | 规则 ID |
| `name` | String | 规则名称 |
| `project_id` | UUID | 所属项目 |
| `trigger_conditions` | Condition[] | 触发条件 |
| `approval_type` | Enum | `sequential`(串行) / `parallel`(并行) / `any_one`(任一) |
| `approvers` | Approver[] | 审批人列表 |
| `auto_approve_timeout` | Duration | 超时自动通过（可选），如 24h |
| `enabled` | Boolean | 是否启用 |

#### 触发条件示例

```
environment = "production" AND change_type IN ["publish", "rollback"]
environment = "staging" AND config_group.tags CONTAINS "high_risk"
```

#### 审批类型

| 类型 | 说明 |
|---|---|
| 串行 (sequential) | 审批人按顺序逐一审批，前一个通过后下一个才能审批 |
| 并行 (parallel) | 所有审批人均需通过 |
| 任一 (any_one) | 任一审批人通过即生效 |

### 9.3 审批单 (Approval Ticket)

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | UUID | 审批单 ID |
| `project_id` | UUID | 所属项目 |
| `type` | Enum | `config_publish` / `config_rollback` / `experiment_start` / `experiment_stop` / `strategy_change` |
| `target_id` | UUID | 关联对象 ID（配置组合 / 实验 / 策略） |
| `target_snapshot` | JSON | 提交时的完整快照 |
| `change_diff` | JSON | 变更差异 |
| `environment` | Enum | 目标环境 |
| `status` | Enum | 见状态流转 |
| `priority` | Enum | `low` / `normal` / `high` / `critical` |
| `submitter_id` | UUID | 提交人 |
| `submit_reason` | String | 提交说明 |
| `approval_records` | ApprovalRecord[] | 审批记录列表 |
| `created_at` | Timestamp | 创建时间 |
| `resolved_at` | Timestamp | 解决时间 |

### 9.4 审批状态流转

```
pending ──(审批人通过)──> approved ──(自动执行)──> completed
    │
    ├──(审批人驳回)──> rejected
    │                    │
    │                    ├──(提交人修改后重新提交)──> pending
    │                    └──(提交人撤回)──> cancelled
    │
    └──(提交人撤回)──> cancelled
```

### 9.5 审批记录 (Approval Record)

| 字段 | 类型 | 说明 |
|---|---|---|
| `approver_id` | UUID | 审批人 |
| `action` | Enum | `approve` / `reject` / `comment` |
| `comment` | String | 审批意见 |
| `action_at` | Timestamp | 操作时间 |

### 9.6 通知机制

| 通知渠道 | 触发场景 | 优先级 |
|---|---|---|
| 站内消息 | 审批单创建、通过、驳回 | P0 |
| 邮件 | 审批单创建提醒、超时提醒 | P1 |
| 企业微信 / 飞书 Webhook | 审批单创建提醒 | P1 |
| Slack Webhook | 审批单创建提醒 | P2 |
| 自定义 Webhook | 所有事件 | P2 |

### 9.7 功能要求

| 功能 | 描述 | 优先级 |
|---|---|---|
| 发起审批 | 配置变更提交时自动创建审批单 | P0 |
| 审批操作 | 通过 / 驳回 / 评论 | P0 |
| 审批列表 | 按状态、类型、提交人筛选 | P0 |
| 审批详情 | 查看变更 Diff、快照、审批历史 | P0 |
| 催办提醒 | 手动催办 / 超时自动提醒 | P1 |
| 加签 | 审批人可临时追加审批人 | P2 |
| 紧急通道 | 紧急情况下管理员可跳过审批直接发布（需记录原因并事后补审） | P1 |
| 审批模板 | 预设常用审批规则模板 | P2 |

---

## 10. 模块六：客户端 SDK 与 API

### 10.1 客户端 SDK

#### 10.1.1 支持语言

| 语言 | 平台 | 优先级 |
|---|---|---|
| Java / Kotlin | Android / 服务端 | P0 |
| Swift | iOS | P0 |
| JavaScript / TypeScript | Web / Node.js | P0 |
| Go | 服务端 | P1 |
| Python | 服务端 / 爬虫 | P1 |
| C / C++ | 嵌入式 / IoT | P2 |

#### 10.1.2 SDK 核心能力

| 能力 | 说明 |
|---|---|
| 初始化 | 连接平台，拉取初始配置 |
| 获取配置 | `getValue(key, defaultValue)` 同步获取（优先读本地缓存） |
| 监听变更 | `onConfigChanged(callback)` 实时监听配置变更 |
| 设备信息上报 | 启动时上报设备 brand/model/os/version 等信息 |
| 本地缓存 | 持久化缓存最新配置，离线时使用缓存兜底 |
| 指标上报 | 上报 AB 实验所需的事件指标 |
| 日志级别控制 | debug / info / warn / error |

#### 10.1.3 SDK 接入示例

```kotlin
// Android SDK 接入示例
val client = YanHuang.Builder()
    .setAppKey("your-app-key")
    .setEnvironment(Environment.PRODUCTION)
    .setDeviceProfile(DeviceProfile(
        brand = Build.BRAND,
        model = Build.MODEL,
        os = "Android",
        osVersion = Build.VERSION.SDK_INT.toString()
    ))
    .build()

// 获取单个配置
val maxRetry: Int = client.getInt("max_retry", defaultValue = 3)
val enableCache: Boolean = client.getBoolean("enable_cache", defaultValue = false)

// 监听变更
client.onConfigChanged("max_retry") { newValue ->
    Log.d("YanHuang", "max_retry changed to $newValue")
}

// 获取整个配置组合的快照
val snapshot: ConfigSnapshot = client.getGroup("homepage_recommend")
```

### 10.2 服务端 API

#### 10.2.1 API 协议

- **主协议**：RESTful HTTP API (JSON)
- **实时推送**：WebSocket / SSE (Server-Sent Events)
- **高性能场景**：gRPC（可选）

#### 10.2.2 核心 API 端点

##### 配置获取

```
GET /api/v1/configs/{project_id}/{environment}
    ?device_brand={brand}
    &device_model={model}
    &device_os={os}
    &ip={ip}                    # 可选，不传则服务端自动识别
    &device_id={device_id}      # 用于 AB 分流
```

**响应**：
```json
{
  "code": 0,
  "data": {
    "config_group": "homepage_recommend",
    "configs": {
      "max_retry": { "type": "number", "value": 5 },
      "timeout_ms": { "type": "number", "value": 3000 },
      "enable_cache": { "type": "boolean", "value": true }
    },
    "experiment": {
      "id": "exp_001",
      "variant_id": "var_b"
    },
    "version": 42,
    "updated_at": "2026-06-01T12:00:00Z"
  }
}
```

##### 设备注册与信息上报

```
POST /api/v1/devices/register
Content-Type: application/json

{
  "device_id": "xxx-yyy-zzz",
  "app_key": "your-app-key",
  "brand": "Xiaomi",
  "model": "Redmi K80",
  "os": "Android",
  "os_version": "14",
  "app_version": "3.2.1"
}
```

##### 实验指标上报

```
POST /api/v1/metrics/report
Content-Type: application/json

{
  "device_id": "xxx-yyy-zzz",
  "experiment_id": "exp_001",
  "metric_name": "click_count",
  "value": 1,
  "timestamp": 1717244400000
}
```

##### 配置变更推送（WebSocket）

```
ws://your-domain/api/v1/ws/configs/{project_id}/{environment}?token={auth_token}

// 服务端推送消息
{
  "type": "config_updated",
  "config_group": "homepage_recommend",
  "version": 43,
  "changed_keys": ["max_retry"],
  "timestamp": "2026-06-01T13:00:00Z"
}
```

#### 10.2.3 管理端 API

| API | 方法 | 说明 |
|---|---|---|
| `/api/v1/admin/config-items` | CRUD | 配置项管理 |
| `/api/v1/admin/config-groups` | CRUD | 配置组合管理 |
| `/api/v1/admin/release-strategies` | CRUD | 放量策略管理 |
| `/api/v1/admin/experiments` | CRUD | AB 实验管理 |
| `/api/v1/admin/approvals` | R/U | 审批单管理 |
| `/api/v1/admin/users` | CRUD | 用户管理 |
| `/api/v1/admin/roles` | CRUD | 角色管理 |
| `/api/v1/admin/audit-logs` | R | 审计日志查询 |
| `/api/v1/admin/environments` | CRUD | 环境管理 |

#### 10.2.4 认证方式

| 场景 | 认证方式 |
|---|---|
| 客户端 SDK | App Key + 签名校验（HMAC-SHA256） |
| 管理端 API | JWT Token（通过 OAuth2 或账密登录获取） |
| Webhook 回调 | Secret Token 校验 |

### 10.3 健康检查与监控

```
GET /health
```

---

## 11. 模块七：管理后台 UI

### 11.1 技术选型建议

| 项 | 选择 | 理由 |
|---|---|---|
| 框架 | React 18（当前实现为 JavaScript，可选迁移 TypeScript） | 生态成熟，可逐步增强类型安全 |
| 组件库 | Ant Design 5 / Arco Design | 企业级 UI 组件 |
| 状态管理 | Zustand / Jotai | 轻量、高性能 |
| 图表 | ECharts / AntV G2 | 数据可视化 |

### 11.2 页面结构

```
炎黄管理后台
│
├── 工作台 (Dashboard)
│   ├── 今日变更概览
│   ├── 待审批事项
│   ├── 运行中实验
│   └── 系统健康状态
│
├── 配置管理
│   ├── 配置组合列表
│   │   └── 配置组合详情
│   │       ├── 配置项列表（内联编辑）
│   │       ├── 版本历史
│   │       ├── 关联放量策略
│   │       └── 关联实验
│   └── 配置搜索（全局）
│
├── 放量策略
│   ├── 策略列表
│   └── 策略编辑器
│       ├── 条件可视化编辑
│       ├── 放量滑块
│       ├── 白名单管理
│       └── 策略预览/模拟
│
├── AB 实验
│   ├── 实验列表
│   ├── 实验创建向导
│   └── 实验详情
│       ├── 变体管理
│       ├── 流量分配饼图
│       ├── 指标数据看板
│       └── 统计分析
│
├── 审批中心
│   ├── 待我审批
│   ├── 我发起的
│   ├── 全部审批单
│   └── 审批规则配置
│
├── 系统管理
│   ├── 用户管理
│   ├── 角色权限管理
│   ├── 项目管理
│   ├── 环境管理
│   └── 通知设置
│
└── 审计日志
    ├── 操作日志
    ├── 登录日志
    └── 日志导出
```

### 11.3 关键交互设计

#### 配置编辑器

- 支持内联编辑：点击配置值直接编辑，修改后高亮标记
- Diff 视图：提交审批前展示变更前后对比（红色删除、绿色新增）
- 批量编辑：勾选多个配置项，批量修改值
- 语法校验：实时校验 key 格式、值类型与约束

#### 放量规则编辑器

- 可视化条件构建器：拖拽式规则组装
- 条件标签：AND/OR 逻辑直观展示
- 实时预览：输入模拟设备信息，即时展示匹配结果
- 流量饼图：实时展示各策略的流量占比

#### AB 实验向导

- Step 1：选择配置组合
- Step 2：创建变体，为每个变体设置配置值
- Step 3：配置流量分配（滑块 + 饼图预览）
- Step 4：设置实验定向（复用放量规则编辑器）
- Step 5：设置观测指标
- Step 6：提交审批

---

## 12. 非功能性需求

### 12.1 性能要求

| 指标 | 目标 |
|---|---|
| 配置获取 API 响应时间 | P50 < 50ms, P99 < 200ms |
| 配置变更端到端生效延迟 | P99 ≤ 3s |
| 管理后台页面加载 | 首屏 < 2s |
| 并发配置获取 | 支持 ≥ 100,000 QPS |
| 数据库写入 | 支持 ≥ 1,000 TPS |

### 12.2 可用性要求

| 指标 | 目标 |
|---|---|
| 平台可用性 | ≥ 99.95%（年停机 ≤ 4.38h） |
| 配置获取 API 可用性 | ≥ 99.99% |
| RPO (数据恢复点) | ≤ 1min |
| RTO (服务恢复时间) | ≤ 5min |

### 12.3 可扩展性

| 维度 | 设计 |
|---|---|
| 水平扩展 | 配置获取服务无状态，支持水平扩容 |
| 多级缓存 | 本地缓存 (LRU) → Redis 集群 → 数据库 |
| 数据分片 | 按项目维度分库（长期） |
| CDN 加速 | 配置快照可推送至 CDN 边缘节点 |

### 12.4 安全性

| 安全项 | 要求 |
|---|---|
| 传输加密 | 全链路 HTTPS / TLS 1.3 |
| 敏感配置加密 | 支持配置值加密存储（AES-256），客户端解密 |
| 操作审计 | 所有写操作记录审计日志，不可篡改 |
| API 限流 | 管理端 API 支持限流（默认 100 req/s/user） |
| CSRF / XSS 防护 | 管理后台内置防护 |
| 密码策略 | 最少 8 位，包含大小写字母+数字，bcrypt 加密存储 |
| 登录安全 | 支持 2FA (TOTP)，登录失败锁定 |

### 12.5 可观测性

| 维度 | 方案 |
|---|---|
| 日志 | 结构化 JSON 日志，支持 ELK / Loki 采集 |
| 指标 | Prometheus 指标暴露，含 API 延迟、错误率、缓存命中率等 |
| 链路追踪 | 支持 OpenTelemetry 标准，对接 Jaeger / Zipkin |
| 告警 | 内置告警规则模板，支持对接 Alertmanager |

---

## 13. 技术架构概要

### 13.1 整体架构

```
                          ┌─────────────┐
                          │  管理后台     │
                          │  (React SPA) │
                          └──────┬──────┘
                                 │ HTTPS
                          ┌──────▼──────┐
                          │  API 网关    │
                          │  (Nginx/     │
                          │   Kong)      │
                          └──────┬──────┘
                                 │
               ┌─────────────────┼─────────────────┐
               │                 │                  │
        ┌──────▼──────┐  ┌──────▼──────┐  ┌───────▼───────┐
        │  管理服务     │  │  配置获取    │  │  WebSocket    │
        │  (Admin API) │  │  服务        │  │  推送服务      │
        └──────┬──────┘  └──────┬──────┘  └───────┬───────┘
               │                │                  │
        ┌──────▼────────────────▼──────────────────▼──────┐
        │                    消息队列                       │
        │                  (Kafka / Redis Stream)          │
        └──────────────────────┬───────────────────────────┘
                               │
        ┌──────────────────────▼───────────────────────────┐
        │                    数据层                          │
        │  ┌──────────┐  ┌─────────┐  ┌──────────────────┐ │
        │  │ MySQL /   │  │ Redis   │  │  Elasticsearch   │ │
        │  │ PostgreSQL│  │ Cluster │  │  (审计日志)       │ │
        │  └──────────┘  └─────────┘  └──────────────────┘ │
        └──────────────────────────────────────────────────┘
```

### 13.2 技术栈建议

| 层 | 技术选择 | 备选 |
|---|---|---|
| 前端 | React 18 + JavaScript + Ant Design 5（可选迁移 TypeScript） | Vue 3 + Arco Design |
| API 网关 | Nginx + 自定义 Lua / Kong | APISIX |
| 后端服务 | Go (Gin / Kratos) | Java (Spring Boot)、Node.js |
| 数据库 | PostgreSQL 16 | MySQL 8 |
| 缓存 | Redis 7 Cluster | — |
| 消息队列 | Kafka 3.x / Redis Stream | RabbitMQ |
| IP 地理库 | MaxMind GeoLite2 (mmdb) | IPIP.net |
| 搜索引擎 | Elasticsearch 8 | Meilisearch |
| 容器编排 | Docker + Kubernetes | Docker Compose (开发) |
| CI/CD | GitHub Actions | GitLab CI |
| 监控 | Prometheus + Grafana | — |
| 日志 | ELK Stack / Loki + Grafana | — |
| 链路追踪 | OpenTelemetry + Jaeger | — |

### 13.3 部署架构

```
┌──────────────────────────────────────────────┐
│                 Kubernetes 集群               │
│                                              │
│  ┌─────────┐  ┌─────────┐  ┌─────────┐     │
│  │ Ingress  │  │ Ingress  │  │ Ingress  │     │
│  │ Controller│  │          │  │          │     │
│  └────┬─────┘  └─────────┘  └─────────┘     │
│       │                                      │
│  ┌────▼─────────────────────────────────────┐│
│  │           Service Mesh / Load Balancer    ││
│  └────┬──────────────────┬──────────────────┘│
│       │                  │                    │
│  ┌────▼──────┐    ┌─────▼──────┐            │
│  │ Admin API │    │ Config API │            │
│  │ Deployment│    │ Deployment │            │
│  │ (x2)      │    │ (x5+)      │            │
│  └────┬──────┘    └─────┬──────┘            │
│       │                  │                    │
│  ┌────▼──────────────────▼──────────────────┐│
│  │              StatefulSet                  ││
│  │  ┌──────┐ ┌──────┐ ┌──────────┐         ││
│  │  │ PG   │ │Redis │ │ Kafka    │         ││
│  │  │Primary│ │Master│ │ Broker   │         ││
│  │  │+Replica│ │+Sentinel│ +Replica│         ││
│  │  └──────┘ └──────┘ └──────────┘         ││
│  └───────────────────────────────────────────┘│
└──────────────────────────────────────────────┘
```

---

## 14. 数据模型设计

### 14.1 ER 图 (核心实体)

```
┌──────────┐     ┌──────────────┐     ┌────────────────┐
│  Project  │────<│  ConfigGroup │────<│  ConfigItem     │
│          │     │              │     │                │
│ id       │     │ id           │     │ id             │
│ name     │     │ project_id   │     │ group_id       │
│ code     │     │ name         │     │ key            │
│          │     │ code         │     │ type           │
│          │     │ owner_ids    │     │ default_value  │
└──────────┘     └──────────────┘     │ constraints    │
                                      └────────┬───────┘
                                               │
                                      ┌────────▼───────┐
                                      │  ConfigVersion  │
                                      │                │
                                      │ id             │
                                      │ config_item_id │
                                      │ version_number │
                                      │ value          │
                                      │ published_by   │
                                      │ published_at   │
                                      └────────────────┘

┌──────────────────┐     ┌────────────────┐
│ ReleaseStrategy  │────>│ ConfigGroup    │
│                  │     └────────────────┘
│ id               │
│ config_group_id  │     ┌────────────────┐
│ environment      │────>│ StrategyCondition│
│ priority         │     │                │
│ rollout_percent  │     │ dimension      │
│ hash_salt        │     │ operator       │
│ enabled          │     │ values         │
└──────────────────┘     └────────────────┘

┌──────────────────┐     ┌────────────────┐
│  Experiment      │────<│  Variant       │
│                  │     │                │
│ id               │     │ id             │
│ config_group_id  │     │ experiment_id  │
│ environment      │     │ name           │
│ status           │     │ is_control     │
│ start_time       │     │ config_values  │
│ end_time         │     │ traffic_weight │
└──────────────────┘     └────────────────┘

┌──────────────────┐     ┌────────────────┐
│  ApprovalTicket  │────<│ ApprovalRecord │
│                  │     │                │
│ id               │     │ id             │
│ type             │     │ ticket_id      │
│ target_id        │     │ approver_id    │
│ target_snapshot  │     │ action         │
│ status           │     │ comment        │
│ submitter_id     │     │ action_at      │
└──────────────────┘     └────────────────┘

┌──────────┐     ┌──────────┐     ┌──────────────┐
│  User    │────<│ UserRole │────>│    Role      │
│          │     │          │     │              │
│ id       │     │ user_id  │     │ id           │
│ username │     │ role_id  │     │ name         │
│ email    │     │ project_id│     │ permissions  │
└──────────┘     └──────────┘     └──────────────┘

┌──────────────────┐
│   AuditLog       │
│                  │
│ id               │
│ actor_id         │
│ action           │
│ resource_type    │
│ resource_id      │
│ before_snapshot  │
│ after_snapshot   │
│ ip_address       │
│ created_at       │
└──────────────────┘
```

### 14.2 核心表结构 (DDL 摘要)

```sql
-- 项目
CREATE TABLE projects (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR(128) NOT NULL,
    code        VARCHAR(64) NOT NULL UNIQUE,
    description TEXT,
    created_at  TIMESTAMP DEFAULT NOW(),
    updated_at  TIMESTAMP DEFAULT NOW()
);

-- 配置组合
CREATE TABLE config_groups (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id  UUID NOT NULL REFERENCES projects(id),
    name        VARCHAR(128) NOT NULL,
    code        VARCHAR(64) NOT NULL,
    description TEXT,
    tags        TEXT[],
    owner_ids   UUID[],
    status      VARCHAR(16) DEFAULT 'active',
    created_at  TIMESTAMP DEFAULT NOW(),
    updated_at  TIMESTAMP DEFAULT NOW(),
    UNIQUE(project_id, code)
);

-- 配置项
CREATE TABLE config_items (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id     UUID NOT NULL REFERENCES projects(id),
    group_id       UUID NOT NULL REFERENCES config_groups(id),
    key            VARCHAR(128) NOT NULL,
    value_type     VARCHAR(16) NOT NULL, -- number/string/boolean
    default_value  TEXT NOT NULL,
    description    VARCHAR(512),
    tags           TEXT[],
    constraints    JSONB,
    status         VARCHAR(16) DEFAULT 'draft',
    created_by     UUID NOT NULL,
    created_at     TIMESTAMP DEFAULT NOW(),
    updated_at     TIMESTAMP DEFAULT NOW(),
    UNIQUE(project_id, key)
);

-- 配置版本
CREATE TABLE config_versions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    config_item_id  UUID NOT NULL REFERENCES config_items(id),
    version_number  INT NOT NULL,
    value           TEXT NOT NULL,
    change_type     VARCHAR(32) NOT NULL,
    change_diff     JSONB,
    published_by    UUID,
    published_at    TIMESTAMP DEFAULT NOW(),
    approval_id     UUID,
    UNIQUE(config_item_id, version_number)
);

-- 放量策略
CREATE TABLE release_strategies (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name               VARCHAR(128) NOT NULL,
    project_id         UUID NOT NULL REFERENCES projects(id),
    config_group_id    UUID NOT NULL REFERENCES config_groups(id),
    environment        VARCHAR(32) NOT NULL,
    priority           INT DEFAULT 0,
    rollout_percentage INT DEFAULT 100,
    hash_salt          VARCHAR(64),
    enabled            BOOLEAN DEFAULT true,
    start_time         TIMESTAMP,
    end_time           TIMESTAMP,
    created_by         UUID NOT NULL,
    created_at         TIMESTAMP DEFAULT NOW(),
    updated_at         TIMESTAMP DEFAULT NOW()
);

-- 策略条件
CREATE TABLE strategy_conditions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    strategy_id UUID NOT NULL REFERENCES release_strategies(id) ON DELETE CASCADE,
    dimension   VARCHAR(64) NOT NULL,  -- brand/model/os/ip_region/...
    operator    VARCHAR(16) NOT NULL,  -- in/not_in/eq/gte/lte/...
    values      TEXT[] NOT NULL
);

-- 策略配置覆盖
CREATE TABLE strategy_overrides (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    strategy_id UUID NOT NULL REFERENCES release_strategies(id) ON DELETE CASCADE,
    config_key  VARCHAR(128) NOT NULL,
    value       TEXT NOT NULL
);

-- 白名单
CREATE TABLE whitelists (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    strategy_id UUID NOT NULL REFERENCES release_strategies(id) ON DELETE CASCADE,
    type        VARCHAR(32) NOT NULL,  -- device_id/ip/user_id
    values      TEXT[] NOT NULL
);

-- AB 实验
CREATE TABLE experiments (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name               VARCHAR(128) NOT NULL,
    project_id         UUID NOT NULL REFERENCES projects(id),
    config_group_id    UUID NOT NULL REFERENCES config_groups(id),
    environment        VARCHAR(32) NOT NULL,
    description        TEXT,
    hypothesis         TEXT,
    status             VARCHAR(16) DEFAULT 'draft',
    hash_salt          VARCHAR(64) NOT NULL,
    start_time         TIMESTAMP,
    end_time           TIMESTAMP,
    created_by         UUID NOT NULL,
    created_at         TIMESTAMP DEFAULT NOW(),
    updated_at         TIMESTAMP DEFAULT NOW()
);

-- 实验变体
CREATE TABLE variants (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experiment_id   UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    name            VARCHAR(64) NOT NULL,
    is_control      BOOLEAN DEFAULT false,
    config_values   JSONB NOT NULL,
    traffic_weight  INT NOT NULL
);

-- 审批单
CREATE TABLE approval_tickets (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id       UUID NOT NULL REFERENCES projects(id),
    type             VARCHAR(32) NOT NULL,
    target_id        UUID NOT NULL,
    target_snapshot  JSONB NOT NULL,
    change_diff      JSONB,
    environment      VARCHAR(32) NOT NULL,
    status           VARCHAR(16) DEFAULT 'pending',
    priority         VARCHAR(16) DEFAULT 'normal',
    submitter_id     UUID NOT NULL,
    submit_reason    TEXT,
    created_at       TIMESTAMP DEFAULT NOW(),
    resolved_at      TIMESTAMP
);

-- 审批记录
CREATE TABLE approval_records (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_id   UUID NOT NULL REFERENCES approval_tickets(id),
    approver_id UUID NOT NULL,
    action      VARCHAR(16) NOT NULL,  -- approve/reject/comment
    comment     TEXT,
    action_at   TIMESTAMP DEFAULT NOW()
);

-- 审计日志
CREATE TABLE audit_logs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_id        UUID NOT NULL,
    action          VARCHAR(64) NOT NULL,
    resource_type   VARCHAR(64) NOT NULL,
    resource_id     UUID,
    before_snapshot JSONB,
    after_snapshot  JSONB,
    ip_address      INET,
    user_agent      TEXT,
    created_at      TIMESTAMP DEFAULT NOW()
);

-- 索引
CREATE INDEX idx_config_items_group ON config_items(group_id);
CREATE INDEX idx_config_items_key ON config_items(project_id, key);
CREATE INDEX idx_config_versions_item ON config_versions(config_item_id, version_number DESC);
CREATE INDEX idx_strategies_group_env ON release_strategies(config_group_id, environment);
CREATE INDEX idx_experiments_status ON experiments(project_id, status);
CREATE INDEX idx_approval_tickets_status ON approval_tickets(project_id, status);
CREATE INDEX idx_audit_logs_actor ON audit_logs(actor_id, created_at DESC);
CREATE INDEX idx_audit_logs_resource ON audit_logs(resource_type, resource_id);
```

---

## 15. 里程碑与版本规划

### Phase 1 — MVP (v0.1) ～ 8 周

| 模块 | 范围 |
|---|---|
| 配置管理 | 配置项 CRUD、配置组合、版本管理、环境管理 |
| 权限 | 基础 RBAC（管理员 + 开发者 + 观察者） |
| API | 配置获取 REST API、管理端基础 API |
| SDK | Android (Kotlin) SDK v0.1 |
| 后台 | 配置管理页面、用户管理页面 |
| 部署 | Docker Compose 一键部署 |

### Phase 2 — 放量与审批 (v0.2) ～ 6 周

| 模块 | 范围 |
|---|---|
| 放量策略 | 设备品牌定向、IP 地理定向、放量比例 |
| 审批 | 审批工作流、审批规则配置、站内通知 |
| SDK | iOS (Swift) SDK v0.1 |
| 后台 | 放量策略编辑器、审批中心页面 |

### Phase 3 — AB 测试 (v0.3) ～ 6 周

| 模块 | 范围 |
|---|---|
| AB 测试 | 实验创建与管理、变体管理、流量分配、指标上报 |
| 数据分析 | 实验数据看板、统计显著性检验 |
| SDK | JavaScript/TypeScript SDK v0.1 |
| 后台 | 实验管理页面、数据看板页面 |

### Phase 4 — 生产就绪 (v1.0) ～ 4 周

| 模块 | 范围 |
|---|---|
| 性能 | 缓存优化、压测达标（100K QPS） |
| 安全 | 安全审计、敏感配置加密、2FA |
| 运维 | K8s Helm Chart、Prometheus 监控面板、告警规则 |
| 文档 | 接入文档、API 文档（OpenAPI 3.0）、部署指南 |
| SDK | Go SDK v0.1、Python SDK v0.1 |

### Phase 5 — 社区与生态 (v1.x) ～ 持续

| 方向 | 内容 |
|---|---|
| SDK 扩展 | C/C++ SDK（IoT 场景）、Flutter SDK |
| 集成 | Prometheus Exporter、Grafana Dashboard 模板 |
| 社区 | Contributor Guide、RFC 流程、插件机制 |
| 企业版 | SSO/LDAP、审计高级导出、SLA 保障（商业闭源） |

---

## 16. 开放源码协议

**MIT License**

```
Copyright © 2026 YanHuang Contributors

Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files (the “Software”), to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED “AS IS”, WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
```

---

## 17. 附录

### 附录 A：配置获取时序图

```
Client              Config API        Redis Cache       PostgreSQL
  │                    │                   │                 │
  │ GET /configs?...   │                   │                 │
  │───────────────────>│                   │                 │
  │                    │                   │                 │
  │                    │  GET cache_key    │                 │
  │                    │──────────────────>│                 │
  │                    │                   │                 │
  │                    │  (cache hit?)     │                 │
  │                    │<──────────────────│                 │
  │                    │                   │                 │
  │                    ├── HIT ──> 返回缓存结果               │
  │                    │                   │                 │
  │                    ├── MISS ──>                         │
  │                    │                   │  SELECT configs │
  │                    │                   │────────────────>│
  │                    │                   │                 │
  │                    │                   │  result         │
  │                    │                   │<────────────────│
  │                    │                   │                 │
  │                    │  计算放量/实验命中                    │
  │                    │                   │                 │
  │                    │  SET cache (TTL 30s)                │
  │                    │──────────────────>│                 │
  │                    │                   │                 │
  │  200 OK + config   │                   │                 │
  │<───────────────────│                   │                 │
  │                    │                   │                 │
```

### 附录 B：IP 地址组配置示例

```json
{
  "group_id": "region_huadong",
  "name": "华东地区",
  "regions": [
    { "country": "中国", "province": "上海市" },
    { "country": "中国", "province": "江苏省" },
    { "country": "中国", "province": "浙江省" },
    { "country": "中国", "province": "安徽省" }
  ],
  "custom_cidrs": [
    "10.0.0.0/8",
    "172.16.0.0/12"
  ]
}
```

### 附录 C：放量策略配置示例

```json
{
  "name": "小米手机灰度放量",
  "config_group_id": "grp_homepage",
  "environment": "production",
  "priority": 100,
  "conditions": [
    { "dimension": "brand", "operator": "in", "values": ["Xiaomi", "Redmi", "POCO"] },
    { "dimension": "os", "operator": "eq", "values": ["Android"] },
    { "dimension": "os_version", "operator": "gte", "values": ["14"] }
  ],
  "config_overrides": {
    "max_retry": 5,
    "enable_cache": true
  },
  "rollout_percentage": 20,
  "whitelist": {
    "device_ids": ["test-device-001", "test-device-002"]
  }
}
```

### 附录 D：AB 实验配置示例

```json
{
  "name": "首页推荐算法实验",
  "config_group_id": "grp_homepage_recommend",
  "environment": "production",
  "hypothesis": "将推荐刷新间隔从30s降低到15s可提升点击率",
  "variants": [
    {
      "name": "对照组",
      "is_control": true,
      "config_values": { "refresh_interval_sec": 30, "max_items": 10 },
      "traffic_weight": 50
    },
    {
      "name": "方案A-高频刷新",
      "is_control": false,
      "config_values": { "refresh_interval_sec": 15, "max_items": 10 },
      "traffic_weight": 25
    },
    {
      "name": "方案B-大列表",
      "is_control": false,
      "config_values": { "refresh_interval_sec": 30, "max_items": 20 },
      "traffic_weight": 25
    }
  ],
  "targeting": [
    { "dimension": "ip_region", "operator": "in", "values": ["一线城市"] }
  ],
  "metrics": [
    { "name": "点击率", "type": "counter", "aggregation": "avg", "is_primary": true },
    { "name": "页面停留时长", "type": "histogram", "aggregation": "p50", "is_primary": false }
  ],
  "start_time": "2026-07-01T00:00:00Z",
  "end_time": "2026-07-15T00:00:00Z"
}
```

---

> **文档维护说明**：本文档随产品迭代持续更新。重大变更需经产品负责人审核并在变更日志中记录。

| 版本 | 日期 | 变更内容 | 作者 |
|---|---|---|---|
| v1.0 | 2026-06-02 | 初稿 | — |