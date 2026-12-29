# 炎黄工程结构

## 后端

```text
cmd/server                 进程入口、配置校验、依赖装配与 HTTP 生命周期
internal/config            环境变量、YAML 与默认值
internal/model             按领域拆分的 GORM 模型与分区迁移语句
internal/repository        按领域拆分的数据访问层，不处理业务规则
internal/service           按领域拆分的业务逻辑、权限与后台维护任务
internal/service/analytics_service.go        SQL 安全解析与只读查询
internal/service/analytics_advanced_service.go 漏斗、留存、属性与导出
internal/service/environment_sync.go         同步预览、快照与回滚
internal/service/approval_template_service.go 审批模板市场
internal/service/device_privacy_service.go   标识重置与匿名化
internal/handler           Gin HTTP/WebSocket 处理器与请求校验
internal/middleware        请求 ID、认证、审计、限流、项目归属和跨域
internal/realtime          WebSocket Hub 与 Redis Pub/Sub
internal/observability     Prometheus 与 OpenTelemetry
internal/crypto            AES-GCM Secret 加密
internal/model/array.go    PostgreSQL text[] / uuid[] 自定义类型
tests                      项目结构与跨模块回归测试
```

服务装配集中在 `internal/service/service.go` 和 `cmd/server/main.go`。领域包保持 Go package 内文件职责拆分，避免把全部模型、仓储或业务逻辑堆放在单文件中。

## 前端

```text
frontend/src/api
├── client.js              Axios 实例与认证拦截器
├── auth.js                登录、2FA
├── project.js             项目
├── config.js              配置组合、配置项、放量策略
├── experiment.js          AB 实验与指标看板
├── approval.js            审批、审批规则、通知渠道
├── app.js                 应用与 App Key
├── user.js                用户、角色与子用户权限
├── device.js              设备、维度统计、重置标识与匿名化
├── analytics.js           SQL、漏斗、留存、事件属性与导出
├── environment.js         环境与同步
├── ip.js                  IP 地址组
├── stats.js               概览与审计
└── index.js               聚合导出
```

页面位于 `frontend/src/pages`，统一布局组件位于 `frontend/src/components`，设计 Token 位于 `frontend/src/theme/tokens.js`。公共组件包括 PageShell、MetricCard、SectionCard、FilterBar、StatusTag 和 DataTable。`SubUserPermissions.js` 负责子用户、全局/项目角色和自定义权限矩阵。

## 部署

```text
deploy/binary        Ubuntu 裸机二进制、systemd、Nginx 反代片段、演示资源初始化脚本
deploy/baota         宝塔部署脚本、Nginx、SQL
deploy/kubernetes    API、PostgreSQL、Redis、前端清单
```

二进制模式的前端静态资源部署到现有 Nginx `root`，浏览器统一访问端口 80；后端只在 `127.0.0.1:9000` 监听，由 Nginx snippet 代理 `/api/`、`/api/v1/ws/` 和 `/health`。

## iOS SDK

```text
sdk/ios/Sources/YanHuangSDK
├── Core                   Client、Configuration、Error
├── Models                 配置、分组、设备模型
├── Telemetry              KV 埋点与实验指标模型
├── Realtime               WebSocket 配置更新订阅
└── Privacy                授权状态与 UIKit 授权弹窗
```

## Android SDK

```text
sdk/android/src/main/java/com/yanhuang/sdk
├── YanHuangClient.java       同步、异步与 WebSocket 公共入口
├── YanHuangConfiguration.java URL、项目、App Key 与超时配置
├── YanHuangException.java    统一受检异常
├── ConfigUpdateSubscription.java WebSocket 订阅生命周期
├── model/                    配置、设备、事件、指标 DTO
└── internal/                 仅供 SDK 使用的工具实现
```

## Flutter SDK

```text
sdk/flutter
├── lib/src/configuration.dart   URL、项目与环境配置、请求限制
├── lib/src/client.dart          隐私门控、配置、设备、事件和实验接口
├── lib/src/device_profile.dart  应用提供的设备画像
├── lib/src/models.dart          DTO
└── test/                        HTTP MockEngine 行为测试
```

## Kotlin Multiplatform SDK

```text
sdk/kmp
├── src/commonMain/kotlin/com/yanhuang/kmp
│   ├── YanHuangKmpClient.kt
│   ├── core/                    Configuration、Exception
│   ├── privacy/                 PrivacyGate
│   ├── device/                  DeviceProfile
│   ├── config/                  配置与实验 DTO
│   └── telemetry/               TrackEvent、ExperimentMetricInput
├── src/androidMain/kotlin/      OkHttp 引擎
├── src/jvmMain/kotlin/          OkHttp 引擎
└── src/iosMain/kotlin/          Darwin 引擎
```

## Android Demo

```text
sdk/android-demo/
├── settings.gradle
├── app/build.gradle
└── app/src/main/java/com/yanhuang/sdk/demo/
    ├── DemoApplication.kt
    ├── DemoViewModel.kt
    ├── MainActivity.kt
    ├── data/
    └── ui/
```

Demo 采用 Kotlin + Jetpack Compose + Material 3，以商城业务为场景，覆盖隐私授权、实时设备档案、远程配置、AB 变体、商品浏览、加购、订单转化、KV 埋点和实验指标上报。

## 发布产物

GitHub Release 同时包含：

- iOS Swift Package 源码压缩包
- Android AAR
- Flutter SDK 源码压缩包
- Kotlin Multiplatform SDK 源码/AAR 与 iOS klib 构建产物
- SHA256 校验文件
- 后端/前端 Docker 镜像构建上下文（仓库 Source code zip/tar.gz 自动附加）
