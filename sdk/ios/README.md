# YanHuang iOS SDK

与当前 YanHuang 后端配置接口对齐的轻量 Swift Package，支持获取项目配置、分组配置（含 AB 实验变体）以及通过 WebSocket 订阅配置变更事件。

## 集成

- 平台：iOS 13+ / macOS 10.15+
- Swift Package Manager：在 Xcode 中选择 `File > Add Package Dependencies...`，指定本目录（`sdk/ios`），或添加本地包依赖：

```swift
.package(path: "../sdk/ios")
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

// 项目配置
let snapshot = try await client.fetchConfig()
let title = snapshot.string("app_title", default: "Default")
let maxRetry = snapshot.int("max_retry", default: 3)

// 分组配置 + AB 实验
let group = try await client.fetchGroupConfig(groupCode: "homepage_recommend")
let variant = group.experiment?.variantID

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

后端当前只实现了配置读取与 WebSocket 推送接口；设备注册、埋点上报等能力尚未提供，本 SDK 不包含对应方法。

## 错误处理

请求与订阅错误统一为 `YanHuangError`：

- `invalidConfiguration(String)`：配置参数缺失或非法
- `invalidURL` / `invalidResponse`：URL 构造或响应异常
- `httpStatus(Int, String?)`：非 2xx 状态码（例如 `401` 表示 `app_key` 与 `package_name` 校验失败）
- `api(code: Int?, message: String)`：HTTP 200 但业务 `code != 0` 或返回 `error`
- `decoding(String)`：响应 JSON 解析失败
- `transport(String)`：网络传输或 WebSocket 失败

## 测试

```bash
cd sdk/ios
swift test
```

> 说明：WebSocket 订阅使用 `URLSessionWebSocketTask`，事件模型通过单元测试覆盖；HTTP 请求通过 `URLSession` 注入与 `URLProtocol` 桩测试覆盖。
