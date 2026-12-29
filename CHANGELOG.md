# Changelog

All notable changes to this project will be documented in this file.

## [0.3.0] - 2026-12-29

### Added
- 设备厂商、品牌、型号、操作系统、系统版本、ROM 版本和应用版本维度统计
- 受控 SQL 分析：PostgreSQL AST 解析、单条 SELECT 限制、表白名单、危险函数拦截、只读超时与缓存
- 漏斗、用户留存、事件属性分析和 CSV 导出接口
- 跨环境同步差异预览、冲突识别、同步记录与事务回滚
- AB 实验 Benjamini-Hochberg 多重比较校正、置信区间和贝叶斯胜出概率
- 实验指标聚合改为按上报权重计算样本数、加权均值和极值
- 审计日志保留策略、后台清理、条件检索与合规 CSV 导出
- 设备标识重置与设备/历史事件匿名化 API
- 审批模板市场、官方内置模板、项目安装和字段级变更审查接口
- Flutter SDK：隐私门控、配置/实验、设备注册、心跳、KV 埋点、10 MiB 本地校验和 WebSocket 订阅
- Kotlin Multiplatform SDK：Android/iOS 共享客户端、Ktor HTTP/WebSocket、协程接口与平台时间实现
- GitHub Pages AI 用户技能文档和 `scripts/install-project-skills.sh`
- `deploy/binary/provision-analytics.sh`：幂等创建只读分析角色，并按业务角色设置分区默认权限
- AI 助手：OpenAI 兼容 Provider、模型加密配置、独立 AI 管理与消耗统计页面
- 项目/全局 Token 配额、Schema 裁剪缓存、用户限流与并发闸
- 两段式 NL2SQL（生成→人工确认执行）、占位符项目隔离、时间范围与 LIMIT 校验
- 24 条 NL2SQL Golden Set 与回归评测
- 实验 AI 解读、审批 AI 摘要、配置 AI 提案、巡检去重/静默/通知
- AI Markdown 统一 DOMPurify 清洗渲染与 Provider 失败降级路径
- 顶部导航常驻 AI 助手入口与右侧抽屉 Agent 对话
- 项目官网首页：根路径 `/` 展示产品能力、AI、SDK、架构与部署，管理后台迁移至 `/admin/`
- Agent SSE 流式输出、停止生成、多轮上下文和项目上下文自动绑定
- React 管理端数据分析页面、跨环境同步差异页面、设备隐私操作、审批模板安装和字段差异弹窗
- 大厂 CRM 风格界面改造：统一设计 Token、PageShell、MetricCard、SectionCard、FilterBar、StatusTag、DataTable
- 运营工作台、项目 360、设备 360 Drawer、实验决策看板、审批字段差异和响应式登录页
- Dashboard 聚合接口 `GET /dashboard/summary`、`GET /dashboard/activity`

### Changed
- 管理控制台接入品牌 Logo 与 PNG favicon
- Android/iOS SDK 同步上报 `manufacturer` 与 `rom_version`
- 配置策略匹配支持厂商和 ROM 维度
- 独立 GitBook 文档工作区保留在本地，不纳入仓库提交范围

## [0.2.0] - 2026-12-28

### Added
- 后端单元测试（配置解析、版本比较、策略条件匹配、放量分桶、实验变体/策略/配置值校验、密码强度与哈希、权限中间件、限流/请求体限制/审计动作解析、缓存降级）与项目结构断言测试
- 前端 Jest 单元测试（权限判断、错误消息提取与标签映射）
- GitHub Actions CI（gofmt、go vet、go test、前端测试与生产构建）
- 前端 Dockerfile（`Dockerfile.frontend`），Compose 中的 Nginx 直接提供前端静态资源并反向代理 API/WebSocket
- `.dockerignore`、`nginx/nginx.ssl.conf.example` 与 `deploy/kubernetes/README.md`
- 后端镜像健康检查与 Nginx 安全响应头、gzip、API 限流
- README 增加实现状态与规划中能力说明、测试/部署说明
- WebSocket 配置变更推送落地：JWT/强制改密/权限校验、项目存在性检查、读写泵与心跳、项目+环境订阅、优雅关闭
- 可选 Redis 缓存（配置热路径 TTL 缓存）与跨副本 Redis Pub/Sub 事件广播，Redis 不可用时自动降级
- 审计日志中间件与查询接口（`GET /audit-logs`、`GET /audit-logs/:id`），登录成功事件记录审计
- 工作台统计接口 `GET /stats/overview`（项目数、待审批数、运行中实验数）
- 应用启用/禁用接口 `POST /apps/:id/status` 及前端操作按钮
- 请求 ID、结构化 JSON 日志、请求体大小限制、登录 IP 限流
- 前端 404 页面、权限感知菜单、标签统一本地化、错误消息统一提取
- 项目管理前端加载态与错误提示改进
- 设备注册、心跳、KV 埋点批量上报与设备列表/存活率/DAU/WAU/MAU 指标接口
- PostgreSQL 按 UTC 日期 RANGE 分区的 `device_events` 表、幂等事件写入、后台分区创建与保留期清理
- 前端“设备与埋点”页面：注册状态、在线状态、存活率、活跃用户量、事件量与事件游标查询
- iOS/Android SDK 设备注册、心跳、实验指标上报与埋点上报能力，并在 SDK 本地执行隐私授权、10 MiB KV value、批量与事件名校验
- iOS/Android SDK 隐私授权弹窗、DeviceProfileProvider 和每次请求实时设备档案采集
- MaxMind 离线 IP 地理服务、IP 地址组、CIDR 白名单及国家/省份/城市策略条件
- 环境实体 CRUD、独立配置发布/归档接口与跨环境策略同步
- 审批规则配置、串行/并行/任一节点、超时自动通过/驳回后台任务
- Webhook、邮件、钉钉、飞书、企业微信通知渠道及发送日志
- AB 实验指标上报、日分区存储、Welch 显著性近似、P 值/提升率看板与胜出推荐
- Prometheus `/metrics`、OpenTelemetry Gin 链路追踪与 W3C 传播
- TOTP 两步验证、AES-GCM 敏感配置加密、Kubernetes 前端 Deployment/Service/Ingress 清单
- 前端环境管理、IP 地址组、流程与通知配置、实验指标看板、2FA 设置页面
- 多租户项目归属强制校验：资源详情路由会先验证调用者的项目级角色与 `project_id`
- 子用户权限页面：项目角色、全局角色、自定义角色与细粒度权限矩阵
- 角色管理 API、权限目录、用户角色批量分配和最后超级管理员保护
- Android Demo App：隐私授权、实时设备档案、配置/分组、设备注册、心跳、KV 事件和实验指标上报
- 新增 PostgreSQL `text[]` / `uuid[]` 自定义模型类型，修复配置组 tags 创建报 malformed array literal
- 新增演示资源初始化脚本，自动创建项目、环境、配置组、配置项、App、IP 地址组和 AB 实验
- Android Demo 通过本地 `demo.properties` 注入 BuildConfig，App Key 不进入 Git
- Android Demo 重写为 Kotlin + Jetpack Compose + Material 3 商城应用，包含首页、商品、详情、购物车、订单和个人中心
- Android Demo 通过 `demo.properties` 注入 BuildConfig，App Key 不进入 Git
- Android Demo 网络配置允许演示服务器明文 HTTP，并修复 Release APK 构建
- 同步更新 API 协议、架构文档与仓库 README
- 同步更新部署总览、API 协议、环境变量、Nginx 请求体上限与合规性说明

### Changed
- 清理仓库中的编译产物与无关文件，补全 `.gitignore`
- Docker Compose 使用 `docker compose`，移除过时 `version`，数据库与 Redis 端口仅绑定回环地址，Nginx 镜像改为构建产物
- Makefile 移除无效 `migrate`/`init` 目标，新增前后端测试、格式化、vet 与 `check` 目标
- Kubernetes 清单移除明文 Secret、使用明确镜像版本与 `IfNotPresent`，Ingress 不再改写路径并增加 WebSocket 超时配置
- 修复前端 7 处 `react-hooks/exhaustive-deps` 警告
- `docs/API.md` 修正创建审批单路径与请求体
- `service.New` 注入缓存与 WebSocket Hub，配置/策略/实验/审批/项目变更后失效缓存并广播事件
- 删除项目改为事务级联软删除并清理关联配置、策略、实验、审批与应用
- 用户删除保护：禁止删除当前登录用户与最后一个有效超级管理员
- 移除/分配项目角色支持 `project_id` 维度过滤
- 移除未使用的 `GenerateSignature` 及 `Handler.RegisterRoutes` 存根
- 前端认证状态由 `localStorage` 改为 `sessionStorage`
- 修复 App 创建后 Secret 展示、审批通过/驳回意见、无意义占位统计等问题
- Nginx 增加 `/api/v1/ws/` WebSocket 代理配置
- API 请求体默认上限由 4MB 调整为可配置 20MB，Nginx `client_max_body_size` 调整为 25MB，以支持单个 10MB KV 埋点值
- 发布管理端路由改为 HashRouter，使 SPA 刷新可直接依赖现有 Nginx 静态站点而无需重写规则
- 二进制部署模式复用服务器现有端口 80，后端 API 仅监听 `127.0.0.1:9000` 并通过独立 Nginx snippet 代理 API、WebSocket 与健康检查
- 文档移除前端 TypeScript 与不存在目录等过期描述

### Fixed
- 修复部分列表页错误提示缺失后端错误信息的问题
- 修复项目详情页加载失败时无反馈的问题

## [0.1.0] - 2026-06-02

### Added
- 初始化项目结构
- 实现配置管理功能（配置项、配置组合、版本管理）
- 实现放量策略管理（设备品牌/型号/系统/版本定向、白名单、放量比例；IP 地理定向为规划中）
- 实现AB测试管理（实验、变体、流量分配）
- 实现审批单与审批记录管理（可配置审批规则为规划中）
- 实现用户认证和RBAC权限系统
- 实现配置获取API（客户端使用）
- 创建Docker Compose部署配置
- 创建Kubernetes API/数据库部署清单（前端与 Secret 模板见 Unreleased 说明）
- 创建基础前端管理后台（React + Ant Design）

### Technical Details
- 后端：Go + Gin + GORM
- 数据库：PostgreSQL 16
- 缓存：Redis 7
- 前端：React 18 + Ant Design 5
- 容器化：Docker + Docker Compose
- 编排：Kubernetes