# 炎黄 - 开源云配置管理平台

**炎黄**是一套开源的云配置（云控）管理平台，面向需要对线上应用/设备进行远程配置管理的团队。平台已实现基础类型配置下发、按设备属性与放量比例的策略匹配、多组 AB 实验、RBAC 权限管控与审批单流程，保障配置变更的安全性与可追溯性。

> 当前实现范围与 PRD 规划存在差异，未实现/规划中的能力见下方“实现状态与规划中能力”。

## 功能特性

### 配置管理
- 配置项 CRUD（支持 Number、String、Boolean 三种基础类型及值约束校验）
- 配置组合管理
- 配置项版本历史与回滚（回滚通过审批单执行）
- 环境范围（dev/staging/production）按字符串字段隔离，无独立的环境实体管理接口

### 放量策略
- 设备维度定向：`brand`、`model`、`os`、`os_version`、`app_version`
- 运算符：`in`、`not_in`、`eq`、`gte`、`lte`、`gt`、`lt`
- 白名单定向：`device_id`、精确匹配的 `ip`
- 放量比例控制（CRC32 哈希分桶，0%~100%）
- 策略优先级与生效时间窗口

### AB 测试
- 多变体实验与流量权重分配（权重总和必须为 100）
- 按设备哈希分桶返回命中变体，支持实验定向条件
- 实验启动、暂停、恢复、终止与结束（选择胜出变体）

### 审批工作流
- 审批单创建、通过、驳回、评论、撤回
- 配置项发布/回滚审批与自动执行
- 审批记录查询

### 权限管理
- RBAC 权限模型
- 项目级角色分配（`UserRole.ProjectID`）
- 用户角色管理
- 当前对项目内资源按 `project_id` 组织，并通过角色权限控制 API 访问；跨项目资源归属的强制校验仍在持续完善

### 实时推送与审计
- WebSocket 配置变更推送（连接时校验 JWT 与配置读取权限，支持客户端心跳）
- 基于 Redis Pub/Sub 的多副本事件广播；Redis 不可用时自动降级为单实例推送
- 审计日志中间件（记录已认证用户的写操作与登录事件）及审计日志查询接口
- 结构化 JSON 日志与请求 ID（`X-Request-ID`）

### 客户端 SDK
- iOS SDK（Swift Package，`sdk/ios`）：`YanHuangClient` 支持项目配置、分组配置（含 AB 实验变体）与 WebSocket 配置变更订阅
- Android SDK（Android Library，`sdk/android`）：提供等价的 Java API、OkHttp HTTP/WebSocket 实现与同步/异步回调
- 集成与接口说明见 `sdk/ios/README.md`、`sdk/android/README.md`

### 应用管理
- 应用注册与管理
- App Key / App Secret 机制
- 包名+App Key 一致性验证

### 实现状态与规划中能力

以下能力在 PRD 中有描述，但当前代码尚未实现，请勿按已上线能力使用：

- IP 地理定向与 IP 地址组（仅支持白名单中精确 IP 匹配，无 IP 地理库、CIDR 或省市维度）
- 可配置审批规则表（串行/并行/任一审批、超时自动通过、通知渠道）
- AB 实验指标上报、实时数据看板、统计显著性检验与胜出推荐（当前仅支持指标定义保存与配置下发）
- 设备注册与设备信息上报接口
- 环境实体 CRUD、跨环境配置同步、配置发布/归档独立流转接口
- 多租户跨项目资源归属的强制校验
- Prometheus 指标、链路追踪、2FA、敏感配置加密、Kubernetes 前端部署清单

## 安全特性

### 密码安全
- 密码在传输层由 HTTPS 保护，后端使用 bcrypt 哈希存储（生产环境必须启用 HTTPS/TLS 终止）
- 默认管理员首次登录强制改密码
- 密码策略：至少 8 位且同时包含字母和数字

### 认证授权
- JWT Token 认证，登录接口按 IP 限流（每分钟 10 次）
- 角色权限控制（RBAC）
- 客户端 App Key 验证，应用支持启用/禁用
- WebSocket 连接校验 Token、强制改密状态与配置读取权限
- 前端认证状态保存在 `sessionStorage`，关闭标签页后自动清除

### 请求与数据保护
- 请求体大小限制（4MB）
- 项目删除采用事务级联清理，避免残留配置与审批数据
- 禁止删除当前登录用户及系统最后一个有效 `super_admin`

## 技术栈

- **后端**: Go + Gin + GORM
- **前端**: React 18 + Ant Design 5
- **数据库**: PostgreSQL 16
- **缓存**: Redis 7（可选；不可用时缓存与跨副本推送自动降级）
- **容器化**: Docker + Docker Compose

## 快速开始

### 使用 Docker Compose（推荐）

1. 克隆项目
```bash
git clone https://github.com/trueWangSyutung/openYanhuang.git yanhuang
cd yanhuang
```

2. 准备环境变量
```bash
cp .env.example .env
# 编辑 .env，替换 POSTGRES_PASSWORD 与 YANHUANG_JWT_SECRET（至少 32 位随机字符串）
```

3. 启动服务
```bash
docker compose up -d --build
```

4. 访问系统
- 前端 + Nginx 入口: http://localhost（同时反代 `/api/v1` 与 `/api/v1/ws/`）
- API 直连地址: http://localhost:8080
- 默认管理员账号：用户名 `admin`，初始密码 `admin`，**首次登录后需要修改密码**

> `POSTGRES_PASSWORD`、`YANHUANG_JWT_SECRET` 为必填环境变量；PostgreSQL 与 Redis 端口仅绑定 `127.0.0.1`，不对外暴露。

### 本地开发

1. 安装依赖
```bash
go mod download
cd frontend && npm ci
```

2. 启动 PostgreSQL 和 Redis
```bash
docker compose up -d postgres redis
```

3. 配置环境变量
```bash
export YANHUANG_DATABASE_DSN="host=localhost user=yanhuang password=CHANGE_ME dbname=yanhuang port=5432 sslmode=disable"
export YANHUANG_REDIS_ADDR="localhost:6379"
export YANHUANG_JWT_SECRET="CHANGE_ME_WITH_RANDOM_SECRET_AT_LEAST_32_CHARS"
```

4. 运行后端
```bash
go run ./cmd/server
```

5. 运行前端
```bash
cd frontend
npm start
```

### 测试与代码检查

```bash
make test-backend   # go test ./...
make test-frontend  # 前端 Jest 测试
make vet            # go vet ./...
make fmt-check      # gofmt 检查
make check          # fmt-check + vet + test-backend

# 移动端 SDK 测试
cd sdk/ios && swift test
cd sdk/android && ANDROID_HOME="$HOME/Library/Android/sdk" ./gradlew test
```

CI 配置在 `.github/workflows/ci.yml`，提交与 PR 时会执行后端、前端、iOS SDK 与 Android SDK 检查。

### 部署文档

完整部署说明见 [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md)，包含部署方式对比、环境变量、升级与故障排查。

- **Docker Compose（推荐）**：`docker compose up -d --build`，由 `Dockerfile.frontend` 构建前端镜像并内置 Nginx 反向代理。
- **HTTPS**：默认 Compose 仅监听 80 端口；生产环境请参考 `nginx/nginx.ssl.conf.example` 挂载证书并启用 443/TLS，反向代理必须为 `/api/v1/ws/` 转发 Upgrade 头并设置长连接超时。
- **宝塔面板**：见 [deploy/baota/DEPLOY.md](deploy/baota/DEPLOY.md)，配套文件包括 `deploy/baota/deploy.sh`、`deploy/baota/nginx.conf`、`deploy/baota/init.sql`。
- **Kubernetes**：见 [deploy/kubernetes/README.md](deploy/kubernetes/README.md)。当前清单包含 API、PostgreSQL 与 Redis，Secret 需通过 `kubectl create secret` 创建，前端需另行构建与部署。
- **客户端 SDK**：见 [sdk/ios/README.md](sdk/ios/README.md) 与 [sdk/android/README.md](sdk/android/README.md)。

## API 文档

完整接口文档见 [docs/API.md](docs/API.md)。

### 认证

| 端点 | 方法 | 说明 |
|------|------|------|
| `/api/v1/auth/register` | POST | 用户注册（默认关闭，需设置 `YANHUANG_AUTH_ALLOW_REGISTER=true`） |
| `/api/v1/auth/login` | POST | 用户登录（明文密码，后端 bcrypt 校验） |

### 应用管理

| 端点 | 方法 | 说明 |
|------|------|------|
| `/api/v1/apps` | POST | 创建应用 |
| `/api/v1/apps/:id` | GET | 获取应用详情 |
| `/api/v1/apps/:id` | PUT | 更新应用 |
| `/api/v1/apps/:id` | DELETE | 删除应用 |
| `/api/v1/apps/:id/regenerate-key` | POST | 重新生成App Key |
| `/api/v1/apps/:id/status` | POST | 启用/禁用应用（`{"status":"active\|disabled"}`） |
| `/api/v1/stats/overview` | GET | 工作台概览统计（项目数、待审批数、运行中实验数） |
| `/api/v1/audit-logs` | GET | 审计日志列表（支持 `actor_id` 或 `resource_type`+`resource_id` 筛选） |
| `/api/v1/audit-logs/:id` | GET | 审计日志详情 |
| `/api/v1/ws/configs/:project_id/:environment` | WS | 配置变更推送（`?token=` 或 Bearer 认证） |

### 客户端配置获取

| 端点 | 方法 | 说明 |
|------|------|------|
| `/api/v1/configs/:project_id/:environment` | GET | 获取项目配置 |
| `/api/v1/configs/:project_id/:environment/:group_code` | GET | 获取配置组合 |

**客户端请求参数**:
| 参数 | 说明 | 必填 |
|------|------|------|
| `app_key` | 应用App Key | 是 |
| `package_name` | 应用包名 | 是 |
| `device_id` | 设备ID | 是 |
| `device_brand` | 设备品牌 | 否 |
| `device_model` | 设备型号 | 否 |
| `device_os` | 操作系统 | 否 |
| `device_os_version` | 系统版本 | 否 |
| `app_version` | 应用版本 | 否 |

**示例请求**:
```bash
curl "http://localhost:8080/api/v1/configs/550e8400-e29b-41d4-a716-446655440000/production?app_key=your_app_key&package_name=com.example.app&device_id=device123&device_brand=Xiaomi"
```

### 配置管理

| 端点 | 方法 | 说明 |
|------|------|------|
| `/api/v1/projects` | CRUD | 项目管理 |
| `/api/v1/config-groups` | CRUD | 配置组合管理 |
| `/api/v1/config-items` | CRUD | 配置项管理 |
| `/api/v1/release-strategies` | CRUD | 放量策略管理 |
| `/api/v1/experiments` | CRUD | AB实验管理 |
| `/api/v1/approvals` | POST | 创建审批单（请求体包含 `project_id`） |
| `/api/v1/approvals` | GET | 审批单查询（`/pending`、`/my`、项目维度列表） |
| `/api/v1/users` | CRUD | 用户管理 |

## 配置参数

| 环境变量 | 说明 | 默认值 |
|----------|------|--------|
| `YANHUANG_SERVER_PORT` | 服务端口 | 8080 |
| `YANHUANG_SERVER_MODE` | 运行模式 | debug |
| `YANHUANG_DATABASE_DSN` | 数据库连接串 | - |
| `YANHUANG_REDIS_ADDR` | Redis 地址（留空禁用缓存） | localhost:6379 |
| `YANHUANG_JWT_SECRET` | JWT 密钥（生产环境至少 32 字符） | - |
| `YANHUANG_SERVER_ALLOWED_ORIGINS` | CORS/WebSocket 允许来源（逗号分隔） | `http://localhost` |
| `YANHUANG_SERVER_TRUSTED_PROXIES` | 受信代理（逗号分隔） | 空 |
| `YANHUANG_AUTH_ALLOW_REGISTER` | 是否开放自助注册 | false |
| `REACT_APP_API_BASE` | 前端 API Base URL（构建时注入） | `/api/v1` |

## 开发指南

### 项目结构

```
yanhuang/
├── cmd/                    # 命令行入口
│   └── server/            # API 服务
├── internal/              # 内部包
│   ├── cache/            # 可选 Redis 缓存封装
│   ├── config/           # 配置
│   ├── handler/          # HTTP 处理器
│   ├── middleware/       # 中间件（认证、审计、限流、安全）
│   ├── model/            # 数据模型
│   ├── realtime/         # WebSocket Hub 与 Redis Pub/Sub
│   ├── repository/       # 数据访问层
│   └── service/          # 业务逻辑层
├── frontend/              # 前端代码
│   ├── src/
│   │   ├── api/          # API 调用
│   │   ├── layouts/      # 布局
│   │   ├── pages/        # 页面
│   │   ├── stores/       # 状态管理
│   │   └── utils/        # 标签、权限与错误处理工具
│   └── package.json
├── deploy/                # 部署配置（宝塔、Kubernetes）
├── docs/                  # API 与部署文档（API.md、DEPLOYMENT.md）
├── sdk/                   # 客户端 SDK
│   ├── ios/               # iOS Swift Package
│   └── android/           # Android Library
├── nginx/                 # Nginx 配置与 HTTPS 示例
├── tests/                 # 项目结构与集成测试入口
├── .github/workflows/     # CI（后端/前端/iOS/Android）
├── docker-compose.yml     # Docker Compose
├── Dockerfile             # 后端镜像
├── Dockerfile.frontend    # 前端 + Nginx 镜像
├── Makefile               # 构建、测试与检查脚本
└── README.md              # 项目说明
```

## 许可证

MIT License