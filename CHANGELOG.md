# Changelog

All notable changes to this project will be documented in this file.

## [Unreleased] - 2026-12-28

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