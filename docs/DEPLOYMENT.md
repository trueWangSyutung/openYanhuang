# 炎黄部署文档

本文档是炎黄云配置平台部署文档的总入口，覆盖 Docker Compose、HTTPS、宝塔面板、Kubernetes、反向代理、客户端 SDK 接入与日常运维。所有命令中的密码、JWT 密钥、域名、证书路径均为占位符，请勿将真实凭据提交到仓库。

## 部署方式一览

| 方式 | 适用场景 | 推荐入口 | 配套文件 |
| --- | --- | --- | --- |
| Docker Compose | 单机快速上线、测试环境 | 本文档「Docker Compose 部署」 | `docker-compose.yml`、`Dockerfile`、`Dockerfile.frontend`、`nginx/nginx.conf`、`.env.example` |
| Ubuntu 二进制 | 已有 PostgreSQL/Redis/Nginx 的裸机环境 | [deploy/binary/README.md](../deploy/binary/README.md) | `deploy/binary/deploy.sh`、`yanhuang.service`、`nginx-api-snippet.conf` |
| Docker Compose + HTTPS | 单机生产环境 | 本文档「HTTPS 与反向代理」 | `nginx/nginx.ssl.conf.example` |
| 宝塔面板（二进制/源码） | 已有宝塔面板的 Linux 服务器 | [deploy/baota/DEPLOY.md](../deploy/baota/DEPLOY.md) | `deploy/baota/deploy.sh`、`deploy/baota/nginx.conf`、`deploy/baota/init.sql` |
| Kubernetes | 多副本集群部署 | [deploy/kubernetes/README.md](../deploy/kubernetes/README.md) | `deploy/kubernetes/api-deployment.yaml`、`database-deployment.yaml`、`frontend-deployment.yaml` |
| 本地开发 | 开发与联调 | [README.md](../README.md)「本地开发」 | `.env.example` |

## 通用要求

- 代码仓库：`git clone https://github.com/trueWangSyutung/openYanhuang.git yanhuang`
- 基础组件：PostgreSQL 14+（Docker Compose 使用 16）、Redis 6+（Docker Compose 使用 7）
- 对外端口：HTTP 80 / HTTPS 443；API 直连端口默认 `8080`
- 健康检查：`GET /health`
- 客户端配置接口：`/api/v1/configs/{project_id}/{environment}[/{group_code}]`
- 设备注册/心跳/事件上报：`/api/v1/device/{project_id}/{environment}/register|heartbeat|events`
- 管理端设备指标：`/api/v1/devices`、`/api/v1/devices/stats`、`/api/v1/device-events`
- 环境、IP 地址组、审批规则、通知渠道与实验指标看板 API：见 [docs/API.md](API.md) 第 15-19 节
- 配置变更推送：`/api/v1/ws/configs/{project_id}/{environment}?token=<JWT>`
- Prometheus：`GET /metrics`（根路径）
- 默认管理员：用户名 `admin`，初始密码 `admin`，**首次登录强制修改密码**

### 核心环境变量

| 环境变量 | 说明 | 是否必填 |
| --- | --- | --- |
| `POSTGRES_PASSWORD` | Docker Compose 中 PostgreSQL 用户 `yanhuang` 的密码 | Docker Compose 必填 |
| `YANHUANG_DATABASE_DSN` | 后端数据库连接串 | 必填 |
| `YANHUANG_JWT_SECRET` | JWT 签名密钥，至少 32 位随机字符串 | 必填 |
| `YANHUANG_REDIS_ADDR` | Redis 地址，留空可降级禁用缓存 | 可选 |
| `YANHUANG_REDIS_PASSWORD` / `YANHUANG_REDIS_DB` | Redis 密码与库号 | 可选 |
| `YANHUANG_SERVER_PORT` / `YANHUANG_SERVER_MODE` | API 端口与 Gin 运行模式 | 可选 |
| `YANHUANG_SERVER_ALLOWED_ORIGINS` | 允许的 CORS / WebSocket Origin，逗号分隔 | 生产建议显式配置 |
| `YANHUANG_SERVER_TRUSTED_PROXIES` | 受信代理 CIDR/IP，逗号分隔；留空表示不信任代理头 | 经反向代理时建议配置 |
| `YANHUANG_AUTH_ALLOW_REGISTER` | 是否开放自助注册，默认 `false` | 可选 |
| `YANHUANG_SERVER_MAX_BODY_SIZE_MB` | API 请求体上限（MB），默认 20；生产反向代理需同步放宽 | 可选 |
| `YANHUANG_TELEMETRY_ONLINE_THRESHOLD_MINUTES` | 在线/存活率阈值，默认 5 分钟 | 可选 |
| `YANHUANG_TELEMETRY_TOUCH_THROTTLE_SECONDS` | 配置请求刷新设备 `last_seen_at` 的最小间隔，默认 60 秒 | 可选 |
| `YANHUANG_TELEMETRY_EVENT_RETENTION_DAYS` | 埋点事件保留天数，默认 90 天 | 可选 |
| `YANHUANG_TELEMETRY_MAX_EVENT_VALUE_BYTES` | 单个埋点 KV value 上限，默认 `10485760`（10 MiB） | 可选 |
| `YANHUANG_TELEMETRY_MAX_EVENTS_PER_BATCH` | 单次事件上报条数上限，默认 100 | 可选 |
| `YANHUANG_TELEMETRY_MAX_PROPERTIES_PER_EVENT` | 单事件 KV key 上限，默认 100 | 可选 |
| `YANHUANG_SECURITY_ENCRYPTION_KEY` | AES-GCM 敏感配置加密密钥（32 字节或其 base64） | 使用 2FA/通知密钥时强烈建议必填 |
| `YANHUANG_GEOIP_DATABASE_PATH` | MaxMind `.mmdb` 文件路径 | IP 地理定向必填 |
| `YANHUANG_GEOIP_CACHE_TTL` | IP 解析缓存秒数，默认 300 | 可选 |
| `YANHUANG_OBSERVABILITY_PROMETHEUS_ENABLED` | 是否暴露 `/metrics`，默认 true | 可选 |
| `YANHUANG_OBSERVABILITY_OTEL_ENDPOINT` | OpenTelemetry OTLP endpoint；留空表示未启用 | 可选 |
| `YANHUANG_NOTIFICATION_TIMEOUT_CHECK_SECONDS` | 审批超时任务检查间隔，默认 60 秒 | 可选 |
| `REACT_APP_API_BASE` | 前端构建时 API Base，默认 `/api/v1` | 构建参数 |

密钥生成示例（不要把输出写入文档或提交）：

```bash
openssl rand -base64 32
```

- 密钥仅通过环境变量或 Secret 注入，不写入仓库、日志和回复。

## Docker Compose 部署

### 1. 准备代码与环境变量

```bash
git clone https://github.com/trueWangSyutung/openYanhuang.git yanhuang
cd yanhuang
cp .env.example .env
```

编辑 `.env`，至少完成：

- 将 `POSTGRES_PASSWORD` 替换为数据库强密码
- 将 `YANHUANG_JWT_SECRET` 替换为 `openssl rand -hex 32` 生成的随机值（至少 32 位）
- 将 `YANHUANG_SERVER_ALLOWED_ORIGINS` 设置为实际访问来源，例如 `http://localhost` 或 `https://your-domain.com`
- 如经反向代理访问，按代理地址配置 `YANHUANG_SERVER_TRUSTED_PROXIES`
- 如使用 TOTP 或通知渠道 Secret，配置 `YANHUANG_SECURITY_ENCRYPTION_KEY`
- 如使用 IP 地理定向，将 MaxMind `.mmdb` 文件挂载到服务端并配置 `YANHUANG_GEOIP_DATABASE_PATH`
- 如需要上报 10 MiB KV value，确认 `YANHUANG_SERVER_MAX_BODY_SIZE_MB` 与 Nginx `client_max_body_size` 均高于实际请求体大小（默认 20MB / 25MB）

> 注意：`.env.example` 默认来源包含 `http://localhost:3000`（供本地前端开发）；Docker Compose 前端入口默认是 `http://localhost`，复制后请按实际入口调整允许来源，否则浏览器 WebSocket 可能因 Origin 校验被拒绝。

### 2. 校验并启动

```bash
docker compose config
docker compose up -d --build
docker compose ps
```

访问地址：

- 前端 + Nginx 入口：`http://localhost`（同时反代 `/api/v1` 与 `/api/v1/ws/`）
- API 直连：`http://localhost:8080`
- 健康检查：`http://localhost/health`、`http://localhost:8080/health`

Compose 中 PostgreSQL（5432）与 Redis（6379）仅绑定 `127.0.0.1`，不对外暴露；数据保存在命名卷 `postgres_data`、`redis_data` 中。API 服务启动时会自动执行 GORM 迁移并初始化默认管理员。

### 3. 更新与回滚

```bash
git pull
docker compose up -d --build
docker compose logs -f api
```

回滚时切换到上一个发布标签或提交后重新 `docker compose up -d --build`，数据库命名卷保持不变。涉及数据库结构变更前，请先备份：

```bash
docker compose exec -T postgres pg_dump -U yanhuang yanhuang > backup.sql
```

## HTTPS 与反向代理

默认 Compose 仅监听 80 端口，生产环境必须启用 HTTPS/TLS 终止。

- 仓库提供完整 HTTPS Nginx 配置示例：`nginx/nginx.ssl.conf.example`（80 强制跳转 443、TLS 1.2/1.3、HSTS、安全响应头、API 限流、WebSocket 代理）
- 若在云负载均衡 / 宿主机 Nginx 终止 TLS，将 HTTPS 请求转发到 Compose 的 80 端口即可，并确保保留 `Host`、`X-Real-IP`、`X-Forwarded-For`、`X-Forwarded-Proto` 请求头
- 若在 Compose Nginx 容器内终止 TLS，可将 `nginx/nginx.ssl.conf.example` 挂载覆盖 `/etc/nginx/nginx.conf`，映射 443 端口与证书目录（例如 `/etc/nginx/ssl/fullchain.pem`、`/etc/nginx/ssl/privkey.pem`），并替换域名、证书路径与 `REACT_APP_API_BASE` 相关配置
- 启用 HTTPS 后，将 `YANHUANG_SERVER_ALLOWED_ORIGINS` 更新为 `https://your-domain.com`
- 后端经代理时，按代理 IP/CIDR 配置 `YANHUANG_SERVER_TRUSTED_PROXIES`，使审计日志、限流与 IP 白名单获取真实客户端 IP

WebSocket 反向代理必须满足：

```nginx
location /api/v1/ws/ {
    proxy_pass http://127.0.0.1:8080;
    proxy_http_version 1.1;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_read_timeout 86400s;
    proxy_send_timeout 86400s;
}
```

## 宝塔面板部署

详细步骤（二进制部署、源码编译部署、systemd 服务、管理脚本、Nginx、SSL、防火墙、常见问题）见 [deploy/baota/DEPLOY.md](../deploy/baota/DEPLOY.md)。

配套文件说明：

| 文件 | 用途 |
| --- | --- |
| `deploy/baota/DEPLOY.md` | 宝塔面板完整部署指南 |
| `deploy/baota/deploy.sh` | 自动安装依赖、编译、生成 systemd 服务与管理脚本 |
| `deploy/baota/nginx.conf` | 面向宝塔站点目录的完整 Nginx 配置（安全头、gzip、限流、WS） |
| `deploy/baota/init.sql` | 可选的手工建表 SQL 参考 |

要点：

1. 在宝塔面板安装 PostgreSQL 14+ 与 Redis 6+，创建数据库与用户
2. 配置文件放在 `/etc/yanhuang/config.yaml`，替换 `database.dsn` 中的占位密码，并用 `openssl rand -hex 32` 生成 `jwt.secret`
3. 建议限制配置权限：`chmod 600 /etc/yanhuang/config.yaml`
4. 使用 systemd 启动服务，并配置 Nginx（优先使用 `deploy/baota/nginx.conf`）
5. 数据库表默认由后端启动时自动迁移；`deploy/baota/init.sql` 为可选手工建表参考
6. 首次登录后立即修改默认管理员密码

## Kubernetes 部署

详细说明见 [deploy/kubernetes/README.md](../deploy/kubernetes/README.md)。清单包含：

- `deploy/kubernetes/database-deployment.yaml`：PostgreSQL 与 Redis
- `deploy/kubernetes/api-deployment.yaml`：API Deployment（2 副本）、Service 与 Ingress（含 WebSocket 长连接超时注解）

部署步骤概要：

```bash
# 1. 构建并推送 API 镜像，替换清单中的 image 为明确版本/构建号
docker build -t <REGISTRY>/yanhuang-api:<TAG> .
docker push <REGISTRY>/yanhuang-api:<TAG>

# 2. 创建 Secret（使用强随机值，勿写入 YAML）
kubectl create secret generic yanhuang-secrets \
  --from-literal=postgres-password='<POSTGRES_PASSWORD>' \
  --from-literal=database-dsn='host=yanhuang-postgres user=yanhuang password=<POSTGRES_PASSWORD> dbname=yanhuang port=5432 sslmode=disable TimeZone=Asia/Shanghai' \
  --from-literal=jwt-secret='<JWT_SECRET>'

# 3. 应用数据库与 API 清单
kubectl apply -f deploy/kubernetes/database-deployment.yaml
kubectl apply -f deploy/kubernetes/api-deployment.yaml
kubectl rollout status deployment/yanhuang-api
```

注意事项：

- 前端清单为 `deploy/kubernetes/frontend-deployment.yaml`，镜像建议由 `Dockerfile.frontend` 构建并推送到私有仓库；其 Ingress 将 `/api/v1` 转发到 `yanhuang-api`
- 若使用外部 Nginx/CDN 托管静态资源，则无需部署前端清单，但必须确保 API/WebSocket 反代规则仍指向集群 Service
- Ingress 默认保留 `/api/v1` 路径；启用 HTTPS 时在集群配置证书与 TLS 终止，并同步更新 `YANHUANG_SERVER_ALLOWED_ORIGINS`
- 集群内通过 Ingress/Nginx 访问时，配置 `YANHUANG_SERVER_TRUSTED_PROXIES` 以获取真实客户端 IP
- Secret 仅通过 `kubectl create secret` 或外部密钥管理系统注入，不要提交到仓库

## 数据库初始化、分区与升级

- 后端启动时调用 `model.AutoMigrate` 自动迁移表结构，并初始化 RBAC 与默认管理员
- `deploy/baota/init.sql` 提供建表 SQL 参考；使用自动迁移时无需手工导入
- 设备数据保存在 `devices` 表，设备维度状态和活跃窗口依赖 `project_id`、`environment`、`device_id`、`last_seen_at` 索引
- 埋点事件保存在按 UTC 日期 RANGE 分区的 `device_events` 表，分区命名 `device_events_YYYYMMDD`；后台任务会补建当日/次日分区，并按 `YANHUANG_TELEMETRY_EVENT_RETENTION_DAYS` 删除过期分区
- AB 指标上报保存在按 UTC 日期 RANGE 分区的 `experiment_metric_reports` 表，支持 `report_id + reported_at` 幂等写入与变体聚合查询
- 多副本会并发执行分区维护，`CREATE/DROP ... IF EXISTS` 为幂等操作；大规模环境建议将分区创建/清理改为外部调度器以降低重复 DDL
- 升级前先备份数据库；升级后观察 `/health` 与 `api` 日志
- 不要随意删除 Docker 命名卷或 Kubernetes PVC，否则会丢失配置与审批数据

## IP 地理与合规配置

- 下载 MaxMind GeoLite2 City 或 GeoIP2 City 的 `.mmdb`，部署到服务端可读路径；仓库不内置、不提交数据库文件
- 使用 GeoLite2 前必须遵守 MaxMind 许可及署名要求；如数据受 GDPR/个人信息保护法规约束，应在隐私政策说明 IP 解析目的、保留期与拒绝方式
- 建议将 GeoIP 文件挂载到 `/var/lib/yanhuang/geoip.mmdb`，并设置 `YANHUANG_GEOIP_DATABASE_PATH`
- 数据库缺失时服务端仍可精确匹配 IP/CIDR/IP 地址组，但国家/省份/城市条件不会命中
- `X-Forwarded-For` 只有在 `YANHUANG_SERVER_TRUSTED_PROXIES` 覆盖反向代理地址时才会被信任，避免伪造 IP 绕过定向策略

## 客户端接入

移动端 SDK 独立存放在 `sdk/` 目录：

- iOS SDK（Swift Package）：[sdk/ios/README.md](../sdk/ios/README.md)
- Android SDK（Android Library）：[sdk/android/README.md](../sdk/android/README.md)

支持能力与后端已实现接口保持一致：

- `fetchConfig`：获取项目配置（`app_key`、`package_name`、`device_id` 与可选设备信息作为查询参数）
- `fetchGroupConfig`：获取分组配置与 AB 实验变体（`experiment.id`、`experiment.variant_id`）
- `requestPrivacy/setPrivacy`：用户同意前禁用配置读取、订阅、注册、心跳与上报；同意后可自动采集设备档案
- `registerDevice` / `heartbeat`：在用户明确授权后注册设备、更新设备存活状态；未授权客户端不得调用
- `reportEvents`：批量上报 KV 埋点事件；SDK 本地限制单个 value 最大 10 MiB、单批最大 100 条，服务端执行最终校验
- `reportExperimentMetric`：上报实验变体指标，支持 `report_id` 幂等
- `observeConfigUpdates`：通过 WebSocket 订阅 `config_updated` 事件（需要已登录管理端用户的 JWT，并具备配置读取权限）

合规接入要求：SDK 必须先调用 `setPrivacy(..., agree=true, policyVersion=...)` 才能读取配置、订阅推送、注册设备、心跳或上报埋点；未同意时客户端本地即拒绝请求。同意后 SDK 可自动采集设备档案；调用前仍应展示隐私政策并取得用户授权。设备删除或用户撤回授权应结合管理端 `DELETE /devices/{id}?hard=true` 与保留期策略执行。当前后端未实现 IP 地理库、指标显著性检验与统计看板，SDK 不包含对应方法。完整协议见 [docs/API.md](API.md)。

## 运维与故障排查

| 现象 | 排查方向 |
| --- | --- |
| 配置接口返回 401 | 检查 `app_key` 与 `package_name` 是否匹配且应用处于启用状态 |
| 浏览器 WebSocket 连接失败 | 检查 Nginx 是否转发 `Upgrade`/`Connection` 头与长超时；检查 `YANHUANG_SERVER_ALLOWED_ORIGINS` 是否包含实际访问来源 |
| WebSocket 返回 403 / 密码修改提示 | 使用已完成首次改密且具备 `config_item:read` 或 `project:read` 权限的账号 JWT |
| 数据库连接失败 | 检查 DSN、数据库用户密码、网络与 `pg_hba.conf`；Kubernetes 检查 Secret 与 Service 名称 |
| 登录接口 429 | 登录按 IP 限流（每分钟 10 次），检查是否有代理头未受信导致 IP 识别异常 |
| 前端刷新 404 | 检查 Nginx `try_files $uri $uri/ /index.html;` 配置 |
| 服务健康检查失败 | 查看 `docker compose logs api` 或 `journalctl -u yanhuang -f`，访问 `/health` 验证 |

常用命令：

```bash
docker compose ps
docker compose logs -f api
docker compose exec api wget -qO- http://127.0.0.1:8080/health
```

## 文档索引

| 文档 | 内容 |
| --- | --- |
| [README.md](../README.md) | 项目介绍、快速开始、本地开发、测试与配置说明 |
| [docs/API.md](API.md) | 完整 REST / WebSocket 接口协议 |
| [docs/ARCHITECTURE.md](ARCHITECTURE.md) | 后端、前端、SDK 模块目录与职责边界 |
| [docs/DEPLOYMENT.md](DEPLOYMENT.md) | 本文档：部署总览、Docker Compose、HTTPS、IP 地理、Kubernetes、运维 |
| [deploy/binary/README.md](../deploy/binary/README.md) | Ubuntu 裸机二进制部署与运维 |
| [deploy/binary/deploy.sh](../deploy/binary/deploy.sh) | 构建并同步二进制、前端和 systemd 服务 |
| [deploy/binary/nginx-api-snippet.conf](../deploy/binary/nginx-api-snippet.conf) | 复用端口 80 的 API/WebSocket 反代片段 |
| [deploy/baota/DEPLOY.md](../deploy/baota/DEPLOY.md) | 宝塔面板部署指南 |
| [deploy/baota/deploy.sh](../deploy/baota/deploy.sh) | 宝塔自动部署脚本 |
| [deploy/baota/nginx.conf](../deploy/baota/nginx.conf) | 宝塔站点 Nginx 配置 |
| [deploy/baota/init.sql](../deploy/baota/init.sql) | 数据库建表 SQL 参考 |
| [deploy/kubernetes/README.md](../deploy/kubernetes/README.md) | Kubernetes 部署说明 |
| [deploy/kubernetes/api-deployment.yaml](../deploy/kubernetes/api-deployment.yaml) | Kubernetes API Deployment / Service / Ingress |
| [deploy/kubernetes/database-deployment.yaml](../deploy/kubernetes/database-deployment.yaml) | Kubernetes PostgreSQL / Redis 清单 |
| [deploy/kubernetes/frontend-deployment.yaml](../deploy/kubernetes/frontend-deployment.yaml) | Kubernetes 前端 Deployment / Service / Ingress |
| [nginx/nginx.conf](../nginx/nginx.conf) | Docker Compose 内置 Nginx 配置 |
| [nginx/nginx.ssl.conf.example](../nginx/nginx.ssl.conf.example) | HTTPS Nginx 配置示例 |
| [sdk/ios/README.md](../sdk/ios/README.md) | iOS SDK 集成文档 |
| [sdk/android/README.md](../sdk/android/README.md) | Android SDK 集成文档 |
