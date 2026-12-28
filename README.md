<div align="center">

# 炎黄 YanHuang

**面向应用与设备的开源云配置、实验与遥测平台**

配置下发 · 放量策略 · AB 实验 · 设备治理 · IP 定向 · 审批工作流 · 实时推送

[Quick Start](#快速开始) · [Features](#核心能力) · [Architecture](#架构) · [SDK](#客户端-sdk) · [Deployment](#部署) · [Roadmap](#路线图)

</div>

<div align="center">

[![CI](https://github.com/trueWangSyutung/openYanhuang/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/trueWangSyutung/openYanhuang/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/trueWangSyutung/openYanhuang?label=release&color=blue)](https://github.com/trueWangSyutung/openYanhuang/releases/tag/v0.2.0)
[![Go](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go)](https://go.dev/)
[![React](https://img.shields.io/badge/React-18-149eca)](https://react.dev/)
[![License](https://img.shields.io/badge/license-MIT-green)](LICENSE)

</div>

## 项目定位

炎黄为需要远程管理客户端配置、灰度发布和 A/B 实验的团队提供一体化平台。后端使用 Go + Gin + GORM，管理端使用 React 18 + Ant Design 5，并提供 iOS、Android SDK；配置、实验、设备和遥测数据统一存储于 PostgreSQL，事件与指标采用按日分区设计以支撑持续增长的数据量。

> 默认管理员为 `admin / admin`，首次登录必须修改密码。生产环境必须启用 HTTPS，并且不得提交任何真实凭据。

## 核心能力

| 领域 | 已提供能力 |
| --- | --- |
| 配置中心 | Number/String/Boolean 配置项、配置组合、值约束、版本历史、回滚、发布与归档 |
| 放量策略 | 设备品牌/型号/系统/版本、CIDR、IP 地址组、国家/省份/城市、比例分桶、优先级、生效窗口 |
| AB 实验 | 多变体流量权重、设备哈希分桶、定向条件、实验生命周期、指标看板与胜出推荐 |
| 设备治理 | SDK 隐私授权、设备注册、心跳、在线状态、存活率、DAU/WAU/MAU、新增趋势 |
| 埋点与指标 | KV 事件批量上报、单个 value 10 MiB 限制、事件分区、幂等指标上报、日分区清理 |
| 流程治理 | 串行/并行/任一审批、超时自动通过/驳回、Webhook/邮件/钉钉/飞书/企业微信通知 |
| 多租户安全 | JWT、TOTP 2FA、RBAC、项目级角色、跨项目归属校验、App Key 验证、审计日志 |
| 实时推送 | WebSocket 配置变更订阅、Redis Pub/Sub 多副本广播、连接权限与 Origin 校验 |
| 云原生运维 | Docker Compose、Nginx、宝塔、Kubernetes 前后端清单、Prometheus、OpenTelemetry |

## 快速开始

### Docker Compose

```bash
git clone https://github.com/trueWangSyutung/openYanhuang.git yanhuang
cd yanhuang

cp .env.example .env
# 设置 POSTGRES_PASSWORD
# 设置 YANHUANG_JWT_SECRET：openssl rand -hex 32
# 设置 YANHUANG_SECURITY_ENCRYPTION_KEY：openssl rand -base64 32

docker compose up -d --build
```

访问：

- 管理端：`http://localhost`
- API：`http://localhost:8080`
- 健康检查：`http://localhost:8080/health`
- Prometheus：`http://localhost:8080/metrics`

### 本地开发

```bash
go mod download
cd frontend && npm ci && cd ..

docker compose up -d postgres redis

export YANHUANG_DATABASE_DSN="host=localhost user=yanhuang password=CHANGE_ME dbname=yanhuang port=5432 sslmode=disable"
export YANHUANG_REDIS_ADDR="localhost:6379"
export YANHUANG_JWT_SECRET="CHANGE_ME_WITH_RANDOM_SECRET_AT_LEAST_32_CHARS"
export YANHUANG_SECURITY_ENCRYPTION_KEY="$(openssl rand -base64 32)"

go run ./cmd/server
cd frontend && npm start
```

### 验证命令

```bash
make check
make test-frontend

cd frontend && CI=true npm run build
cd sdk/ios && swift test
cd sdk/android && ANDROID_HOME=/path/to/android-sdk ./gradlew test assembleRelease
```

## 架构

```mermaid
flowchart LR
    IOS["iOS SDK"] --> API["Go API"]
    Android["Android SDK"] --> API
    Browser["React Admin"] --> Nginx["Nginx"]
    Nginx --> API
    Nginx --> WS["WebSocket Hub"]

    API --> PG[("PostgreSQL\n配置 / 实验 / 设备 / 分区事件")]
    API --> Redis[("Redis\n缓存 / Pub/Sub")]
    API --> Geo["MaxMind .mmdb"]
    API --> Notify["Webhook / Email / IM"]
    Prometheus["Prometheus"] --> API
    API --> OTel["OpenTelemetry"]
    WS --> Devices["Registered Devices"]
    API --> Devices
```

完整模块边界见 [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)。

```text
openYanhuang/
├── cmd/server              # API 进程入口与路由装配
├── internal/
│   ├── config              # 配置加载
│   ├── model               # 领域数据模型与分区迁移
│   ├── repository          # PostgreSQL 数据访问
│   ├── service             # 配置、设备、实验、审批、通知、IP 等领域逻辑
│   ├── handler             # HTTP / WebSocket 处理器
│   ├── middleware          # 认证、审计、项目归属、限流
│   ├── realtime            # WebSocket Hub 与 Redis 广播
│   ├── observability       # Prometheus 与 OpenTelemetry
│   └── crypto              # AES-GCM Secret 加密
├── frontend/src/api        # 按领域拆分的 Axios API 模块
├── frontend/src/pages      # Ant Design 管理页面
├── sdk/ios                 # Swift Package
├── sdk/android             # Android Library + AAR
├── sdk/android-demo        # Android Demo App
├── deploy/baota            # 宝塔部署指南与 Nginx/SQL
├── deploy/kubernetes       # API、数据库、Redis、前端清单
└── docs                    # API、架构与部署文档
```

## 客户端 SDK

### iOS

```swift
import YanHuangSDK

let configuration = try YanHuangConfiguration(
    baseURL: URL(string: "https://config.example.com")!,
    projectID: "project-uuid",
    environment: "production",
    appKey: "your-app-key",
    packageName: "com.example.app",
    deviceProfile: DeviceProfile(deviceID: "custom-device-id")
)

let client = YanHuangClient(configuration: configuration)

// SDK 弹出隐私授权；未同意时所有网络与遥测能力均被禁用。
client.requestPrivacy(from: viewController) { _ in }

let snapshot = try await client.fetchConfig()
let group = try await client.fetchGroupConfig(groupCode: "homepage_recommend")

try await client.registerDevice(consent: true)
try await client.reportEvents([
    TrackEvent(
        eventID: "event-1",
        name: "checkout.completed",
        date: Date(),
        properties: [
            "order_amount": .number(99.9),
            "currency": .string("CNY")
        ]
    )
])
```

### Android

```java
YanHuangClient client = new YanHuangClient(configuration);

client.requestPrivacy(activity, "用户协议与隐私政策", "同意后方可使用 SDK 能力。",
    new YanHuangClient.PrivacyCallback() {
        @Override public void onGranted(DeviceProfile profile) { }
        @Override public void onDenied() { }
        @Override public void onError(YanHuangException error) { }
    });

ConfigSnapshot snapshot = client.fetchConfig();
GroupConfigSnapshot group = client.fetchGroupConfig("homepage_recommend");
DeviceResponse device = client.registerDevice(true);
EventReportResult events = client.reportEvents(Collections.singletonList(event));

ExperimentMetricResult metric = client.reportExperimentMetric(
    ExperimentMetricInput.builder("exp-id", "variant-id", "conversion", 1D)
        .reportId("report-1")
        .metadata("order_amount", 99.9)
        .build()
);
```

SDK 隐私规则：

- 用户同意前禁止配置读取、订阅、设备注册、心跳和事件上传。
- 设备品牌、型号、系统版本与应用版本在每次请求前实时采集，不复用过期档案。
- 撤回授权会清除 SDK 自动采集的设备档案并阻断后续请求。
- 后端仍要求设备注册显式传入 `consent=true`；服务端可进一步禁用或硬删除设备。

详细文档：[iOS SDK](sdk/ios/README.md) · [Android SDK](sdk/android/README.md) · [Android Demo](sdk/android-demo/README.md)

## API 摘要

| 能力 | 端点 |
| --- | --- |
| 项目配置 | `GET /api/v1/configs/{project_id}/{environment}` |
| 分组与实验 | `GET /api/v1/configs/{project_id}/{environment}/{group_code}` |
| 设备注册 | `POST /api/v1/device/{project_id}/{environment}/register` |
| 心跳 | `POST /api/v1/device/{project_id}/{environment}/heartbeat` |
| KV 埋点 | `POST /api/v1/device/{project_id}/{environment}/events` |
| 实验指标 | `POST /api/v1/metrics/experiments/{experiment_id}/reports` |
| 设备指标 | `GET /api/v1/devices/stats` |
| 子用户与角色 | `GET /api/v1/roles` · `PUT /api/v1/users/{user_id}/roles` |
| 实时推送 | `WS /api/v1/ws/configs/{project_id}/{environment}` |
| Prometheus | `GET /metrics` |

完整协议见 [docs/API.md](docs/API.md)。

## 部署

| 场景 | 入口 | 说明 |
| --- | --- | --- |
| Docker Compose | [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md) | 推荐的一键部署、升级、备份与 HTTPS 指南 |
| Ubuntu 二进制 | [deploy/binary/README.md](deploy/binary/README.md) | 独立二进制 + systemd，前端复用端口 80 |
| 宝塔面板 | [deploy/baota/DEPLOY.md](deploy/baota/DEPLOY.md) | 二进制/源码部署、systemd、Nginx、数据库脚本 |
| Kubernetes | [deploy/kubernetes/README.md](deploy/kubernetes/README.md) | API、PostgreSQL、Redis、前端 Deployment/Service/Ingress |
| Nginx HTTPS | [nginx/nginx.ssl.conf.example](nginx/nginx.ssl.conf.example) | TLS、HSTS、API 限流与 WebSocket 长连接 |
| IP 地理 | [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md#ip-地理与合规配置) | MaxMind 离线数据库挂载与合规说明 |

## 数据与合规设计

- 埋点与实验指标按 UTC 日分区，支持批量写入、过期分区清理和幂等上报。
- 设备数据仅在用户授权后创建，管理端支持禁用、软删除和硬删除。
- 事件列表默认不返回 KV payload，减少管理查询造成的数据暴露。
- 通知 Token、SMTP 密码、TOTP Secret、AppSecret 使用 AES-GCM 加密存储。
- 项目资源访问同时校验角色权限与项目归属。
- IP 地理依赖部署者持有的 MaxMind 许可；仓库不内置或再分发 `.mmdb`。

已知边界：

- 实验显著性目前采用大样本 Welch z 近似，不包含贝叶斯分析、多重比较校正或自动实施胜出变体。
- 跨环境同步不包含冲突预览、增量差异对比与一键回滚。
- IP 地理能力在未挂载数据库时仅保留精确 IP、CIDR 和地址组匹配。

## 配置参数

常用环境变量：

| 变量 | 说明 |
| --- | --- |
| `YANHUANG_DATABASE_DSN` | PostgreSQL 连接串 |
| `YANHUANG_JWT_SECRET` | JWT 签名密钥，至少 32 位 |
| `YANHUANG_SECURITY_ENCRYPTION_KEY` | 敏感配置 AES-GCM 密钥 |
| `YANHUANG_GEOIP_DATABASE_PATH` | MaxMind `.mmdb` 路径 |
| `YANHUANG_TELEMETRY_MAX_EVENT_VALUE_BYTES` | 单个 KV value 上限，默认 10 MiB |
| `YANHUANG_TELEMETRY_EVENT_RETENTION_DAYS` | 事件保留天数，默认 90 |
| `YANHUANG_OBSERVABILITY_PROMETHEUS_ENABLED` | 是否暴露 Prometheus 端点 |
| `YANHUANG_OBSERVABILITY_OTEL_ENDPOINT` | OTLP Trace endpoint |

完整列表见 [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md#核心环境变量)。

## 开发与贡献

- 贡献流程：[CONTRIBUTING.md](CONTRIBUTING.md)
- 安全漏洞报告：[SECURITY.md](SECURITY.md)
- 变更记录：[CHANGELOG.md](CHANGELOG.md)
- 产品需求与历史规划：[PRD.MD](PRD.MD)

提交前至少运行：

```bash
make check
make test-frontend
cd frontend && CI=true npm run build
```

涉及 SDK 时额外运行：

```bash
cd sdk/ios && swift test
cd sdk/android && ANDROID_HOME=/path/to/android-sdk ./gradlew test assembleRelease
```

## 版本发布

`v0.2.0` Release 已附带：

- `yanhuang-ios-sdk-v0.2.0.zip`
- `yanhuang-android-sdk-v0.2.0.aar`
- `SHA256SUMS.txt`
- GitHub 自动生成的 Source code 压缩包

本地生成产物：

```bash
./scripts/release.sh v0.2.0
```

发布地址：[GitHub Release](https://github.com/trueWangSyutung/openYanhuang/releases/tag/v0.2.0)

## 路线图

### v0.3 计划方向

- [ ] 跨环境同步冲突预览、差异对比与回滚
- [ ] 实验多重比较校正、置信区间展示与 Bayesian AB 分析
- [ ] 管理端数据导出、留存漏斗与事件属性分析
- [ ] OpenTelemetry backend/database 自动插桩与采样策略
- [ ] 审计日志保留策略与合规导出
- [ ] 设备标识重置和匿名化 API
- [ ] 审批模板市场与细粒度字段级变更审查

### 长期目标

- [ ] ClickHouse 可选事件分析后端
- [ ] SDK 自动化发布与版本兼容矩阵
- [ ] 配置依赖关系、Schema Registry 与变更影响分析

## 技术栈

- **后端：** Go、Gin、GORM、PostgreSQL、Redis
- **管理端：** React 18、Ant Design 5、Axios
- **SDK：** Swift Package、OkHttp、Java Android Library
- **可观测性：** Prometheus、OpenTelemetry、结构化日志
- **交付：** Docker、Docker Compose、Nginx、宝塔、Kubernetes

## 致谢

感谢以下开源项目与数据源：

- [Go](https://go.dev/)、[Gin](https://gin-gonic.com/)、[GORM](https://gorm.io/)
- [React](https://react.dev/)、[Ant Design](https://ant.design/)
- [OkHttp](https://square.github.io/okhttp/)
- [MaxMind GeoLite2](https://dev.maxmind.com/geoip/geolite2-free-geolocation-data)

## 许可证

本项目基于 [MIT License](LICENSE) 开源。使用 IP 地理数据时，请自行遵守 MaxMind 或相应数据提供方的许可条款。
