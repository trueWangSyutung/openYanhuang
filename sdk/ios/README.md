# YanHuang iOS SDK

与当前 YanHuang 后端配置与遥测接口对齐的轻量 Swift Package，支持用户授权后的设备档案采集、项目/分组配置获取、AB 实验变体读取、设备注册、心跳、KV 埋点、实验指标上报、统计看板数据消费以及 WebSocket 配置变更订阅。

## 集成

- 平台：iOS 13+ / macOS 10.15+
- Swift Package Manager：在 Xcode 中选择 `File > Add Package Dependencies...`，指定本目录（`sdk/ios`），或添加本地包依赖：

```swift
.package(path: "../sdk/ios")
```

## 模块结构

```text
Sources/YanHuangSDK/
├── Core/       # Client、Configuration、Error
├── Models/     # 配置、分组、设备 DTO
├── Realtime/   # WebSocket 配置订阅
├── Telemetry/  # KV 埋点与实验指标 DTO
└── Privacy/    # 隐私授权状态与 UIKit 授权弹窗
```

## 快速开始

```swift
import YanHuangSDK

let configuration = try YanHuangConfiguration(
    baseURL: URL(string: "https://config.example.com")!,
    projectID: "your_project_id",
    environment: "production",
    appKey: "your_app_key",
    packageName: "com.example.app",
    deviceProfile: DeviceProfile(
        deviceID: deviceID,
        brand: "Apple",
        model: "iPhone",
        os: "iOS",
        osVersion: UIDevice.current.systemVersion,
        appVersion: Bundle.main.infoDictionary?["CFBundleShortVersionString"] as? String
    ),
    groupCode: "homepage_recommend" // 可选
)

let client = YanHuangClient(configuration: configuration)

// iOS SDK 自带用户协议/隐私政策授权框。同意后保存 provider，
// 每次配置请求都会重新调用 DeviceProfile.current() 获取设备信息。
client.requestPrivacy(from: viewController) { result in
    switch result {
    case .success(let profile):
        print("privacy granted: \(profile.model ?? "unknown")")
    case .failure(let error):
        print("privacy denied: \(error)")
    }
}

// 如果宿主 App 已有自己的隐私弹窗，可只把结果告诉 SDK：
// client.setPrivacy(agree: true, policyVersion: "2026-12", provider: { DeviceProfile.current() })

// 项目配置
let snapshot = try await client.fetchConfig()
let title = snapshot.string("app_title", default: "Default")
let maxRetry = snapshot.int("max_retry", default: 3)

// 分组配置 + AB 实验
let group = try await client.fetchGroupConfig(groupCode: "homepage_recommend")
let variant = group.experiment?.variantID

// 仅在用户明确同意隐私政策/数据处理后调用；未同意时不得注册设备或上报埋点
let device = try await client.registerDevice(consent: true)

// 定期心跳，更新设备存活状态
let aliveDevice = try await client.heartbeat()

// KV 埋点批量上报：单批默认不超过100条，单个 value 序列化后不超过10 MiB
let eventResult = try await client.reportEvents([
    TrackEvent(
        eventID: "event_001",
        name: "checkout.completed",
        date: Date(),
        properties: [
            "order_amount": .number(99.9),
            "currency": .string("CNY"),
            "items": .array([.string("sku_1")])
        ]
    )
])

let metricResult = try await client.reportExperimentMetric(
    experimentID: "exp_001",
    variantID: group.experiment?.variantID ?? "variant-a",
    metricName: "conversion",
    value: 1,
    count: 1,
    reportID: "report_001"
)

// WebSocket 配置变更订阅（token 需为已登录管理端用户的 JWT）
let subscription = try client.observeConfigUpdates(token: adminToken) { event in
    print("config changed: \(event.version), keys: \(event.changedKeys ?? [])")
} onError: { error in
    print("websocket error: \(error)")
} onClosed: { code, reason in
    print("websocket closed: \(code ?? 0) \(reason ?? "")")
}

// 退出页面时取消订阅
subscription.cancel()
```

## 接口说明

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| `GET` | `/api/v1/configs/{project_id}/{environment}` | 获取项目配置，自动携带 `app_key`、`package_name`、`device_id` 和设备信息 |
| `GET` | `/api/v1/configs/{project_id}/{environment}/{group_code}` | 获取分组配置，响应包含 `experiment.id` 与 `experiment.variant_id` |
| `WS` | `/api/v1/ws/configs/{project_id}/{environment}?token=...` | 订阅 `config_updated` 事件 |

| `POST` | `/api/v1/device/{project_id}/{environment}/register` | 用户授权后注册设备 |
| `POST` | `/api/v1/device/{project_id}/{environment}/heartbeat` | 更新设备最后上报时间与存活状态 |
| `POST` | `/api/v1/device/{project_id}/{environment}/events` | 批量上报 KV 埋点事件 |
| `POST` | `/api/v1/metrics/experiments/{experiment_id}/reports` | 上报 AB 实验指标 |

后端当前已实现配置读取/设备遥测/WebSocket 推送接口；统计显著性检验、实验指标看板、IP 地理库等规划能力尚未提供，本 SDK 不包含对应方法。

## 错误处理

请求与订阅错误统一为 `YanHuangError`：

- `invalidConfiguration(String)`：配置参数缺失或非法
- `invalidURL` / `invalidResponse`：URL 构造或响应异常
- `httpStatus(Int, String?)`：非 2xx 状态码（例如 `401` 表示 `app_key` 与 `package_name` 校验失败）
- `api(code: Int?, message: String)`：HTTP 200 但业务 `code != 0` 或返回 `error`
- `decoding(String)`：响应 JSON 解析失败
- `transport(String)`：网络传输或 WebSocket 失败
- `invalidEvent(String)`：事件为空、名称、批量大小或 KV key 不符合 SDK 校验
- `eventValueTooLarge(String)`：单个事件 value 序列化后超过 10 MiB

## 合规性要求

- `requestPrivacy(from:viewController:...)` 会由 SDK 弹出同意/不同意授权框；同意后注册 DeviceProfileProvider。
- 所有 SDK 功能在用户同意前均返回 `privacyNotAgreed`，包括配置读取、分组配置、设备注册、心跳、埋点上传和 WebSocket 订阅。
- `DeviceProfile.current()` 在每次请求前实时读取 `UIDevice.current` 与 App 版本，不读取广告标识符，也不缓存过期设备档案。
- 如宿主 App 已有自己的隐私弹窗，可调用 `setPrivacy(agree: true, policyVersion:, provider:)` 开启 SDK。
- 用户撤回授权时调用 `setPrivacy(agree: false)`，SDK 会清除 provider 和设备档案并阻止后续请求。
- `registerDevice(consent:)` 必须传入 `true` 才会持久化设备记录；SDK 不会在 `fetchConfig` / `fetchGroupConfig` 中自动注册设备。
- `reportEvents` 仅允许向已注册且未禁用的设备上报；调用前应在 App 隐私弹窗中获得用户授权。
- 建议只采集业务必需字段，并在隐私政策中说明 `device_id`、设备型号、系统版本、应用版本与埋点属性的用途和保留期。
- 用户撤回授权或删除数据时，SDK 应停止后续上报，并由服务端管理员执行禁用、软删除或 `hard=true` 硬删除。

## 测试

```bash
cd sdk/ios
swift test
```

> 说明：WebSocket 订阅使用 `URLSessionWebSocketTask`，事件模型通过单元测试覆盖；HTTP 请求通过 `URLSession` 注入与 `URLProtocol` 桩测试覆盖。
