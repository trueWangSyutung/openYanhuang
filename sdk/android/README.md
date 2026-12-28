# YanHuang Android SDK

与当前 YanHuang 后端配置与遥测接口对齐的轻量 Android Library，使用 OkHttp 实现 HTTP 与 WebSocket，支持 SDK 隐私授权弹窗、实时设备档案采集、项目/分组配置获取、AB 实验变体读取、设备注册、心跳、KV 埋点、实验指标上报、统计看板数据消费以及配置变更订阅。

## 构建与集成

- 语言：Java 17 编译，Android `minSdk 21`
- 构建：Android Gradle Plugin 8.13.2 + Gradle 8.14.3
- 依赖：OkHttp 4.12.0（仅内部使用，不泄露到公开 API）

本地构建：

```bash
cd sdk/android
ANDROID_HOME="$HOME/Library/Android/sdk" ./gradlew test
```

发布到本地 Maven 或作为 Gradle 模块引用：

```gradle
// settings.gradle
include ':yanhuang-sdk'
project(':yanhuang-sdk').projectDir = file('../sdk/android')

// app/build.gradle
implementation project(':yanhuang-sdk')
```

生成 AAR：

```bash
cd sdk/android
ANDROID_HOME="$HOME/Library/Android/sdk" ./gradlew assembleRelease
```

产物位于 `build/outputs/aar/yanhuang-android-sdk-release.aar`。

## 快速开始

主要 API 分布在：

- `com.yanhuang.sdk`：`YanHuangClient`、`YanHuangConfiguration`、`YanHuangException`、`ConfigUpdateSubscription`
- `com.yanhuang.sdk.model`：配置、设备、事件与实验指标 DTO
- `com.yanhuang.sdk.internal`：仅供 SDK 使用的工具类，不建议业务直接依赖

```java
import com.yanhuang.sdk.YanHuangClient;
import com.yanhuang.sdk.YanHuangConfiguration;
import com.yanhuang.sdk.YanHuangException;
import com.yanhuang.sdk.model.ConfigSnapshot;
import com.yanhuang.sdk.model.DeviceProfile;
import com.yanhuang.sdk.model.DeviceResponse;
import com.yanhuang.sdk.model.EventReportResult;
import com.yanhuang.sdk.model.ExperimentMetricInput;
import com.yanhuang.sdk.model.ExperimentMetricResult;
import com.yanhuang.sdk.model.GroupConfigSnapshot;
import com.yanhuang.sdk.model.TrackEvent;

// 推荐：隐私授权后由 SDK 通过 Context 实时采集
DeviceProfile deviceProfile = DeviceProfile.fromContext(appContext);

// 如需自定义设备 ID，也可以继续使用 Builder
DeviceProfile customProfile = DeviceProfile.builder(customDeviceId)
    .brand(Build.BRAND)
    .model(Build.MODEL)
    .os("Android")
    .osVersion(Build.VERSION.RELEASE)
    .appVersion(appVersion)
    .build();

YanHuangConfiguration configuration = YanHuangConfiguration.builder(
    "https://config.example.com",
    "your_project_id",
    "production",
    "your_app_key",
    "com.example.app",
    deviceProfile
)
    .groupCode("homepage_recommend") // 可选
    .timeoutMillis(10_000)
    .build();

YanHuangClient client = new YanHuangClient(configuration);

// SDK 主动弹出用户协议/隐私政策授权框。
// 同意后保存 ApplicationContext，并在每次请求时实时读取 Build/PackageManager 信息。
client.requestPrivacy(
    activity,
    "用户协议与隐私政策",
    "继续使用 YanHuang SDK 前，请同意用户协议与隐私政策。SDK 将获取设备品牌、型号、系统和应用版本等信息。",
    new YanHuangClient.PrivacyCallback() {
        @Override
        public void onGranted(DeviceProfile profile) {
            // profile.brand/model/os/osVersion/appVersion 均为本次请求前实时读取
        }

        @Override
        public void onDenied() {
            // SDK 已关闭，不会发起任何请求
        }

        @Override
        public void onError(YanHuangException error) {
        }
    }
);

// 如果宿主 App 已有自己的隐私弹窗，可只把结果告诉 SDK：
// client.setPrivacy(context, true, "2026-12");

// 同步请求（不要在主线程调用）
try {
    ConfigSnapshot snapshot = client.fetchConfig();
    String title = snapshot.getString("app_title", "Default");
    int maxRetry = snapshot.getInt("max_retry", 3);

    GroupConfigSnapshot group = client.fetchGroupConfig("homepage_recommend");
    String variantId = group.getExperiment() != null ? group.getExperiment().getVariantId() : null;
} catch (YanHuangException e) {
    // 按 e.getKind() 处理错误
}

// 异步请求：默认在 OkHttp 回调线程执行，可传入主线程 Executor
client.fetchConfig(new YanHuangClient.Callback<ConfigSnapshot>() {
    @Override
    public void onSuccess(ConfigSnapshot snapshot) {
        // 更新 UI
    }

    @Override
    public void onError(YanHuangException error) {
        // 处理错误
    }
});

// 仅在用户明确同意隐私政策/数据处理后调用
try {
    DeviceResponse device = client.registerDevice(true);
    DeviceResponse alive = client.heartbeat();

    TrackEvent event = TrackEvent.builder("checkout.completed")
        .eventId("event_001")
        .eventTimeMillis(System.currentTimeMillis())
        .property("order_amount", 99.9)
        .property("currency", "CNY")
        .property("items", java.util.Arrays.asList("sku_1", "sku_2"))
        .build();

    EventReportResult result = client.reportEvents(java.util.Collections.singletonList(event));

    ExperimentMetricResult metric = client.reportExperimentMetric(
        ExperimentMetricInput.builder("exp_001", group.getExperiment().getVariantId(), "conversion", 1D)
            .count(1)
            .reportId("report_001")
            .metadata("order_amount", 99.9)
            .build()
    );
} catch (YanHuangException e) {
    // 处理注册、心跳或埋点错误
}

// WebSocket 配置变更订阅（token 需为已登录管理端用户的 JWT）
ConfigUpdateSubscription subscription = client.observeConfigUpdates(
    adminToken,
    new YanHuangClient.ConfigUpdateListener() {
        @Override
        public void onEvent(ConfigUpdatedEvent event) {
            // 拉取最新配置
        }

        @Override
        public void onError(YanHuangException error) {
            // 连接或解析失败
        }

        @Override
        public void onClosed(int code, String reason) {
            // 连接关闭
        }
    }
);

// 退出页面时取消订阅
subscription.cancel();
```

如需把异步回调切到主线程，可在构造客户端时传入 Executor：

```java
Executor callbackExecutor = command -> new Handler(Looper.getMainLooper()).post(command);
YanHuangClient client = new YanHuangClient(configuration, new OkHttpClient(), callbackExecutor);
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

请求与订阅错误统一为受检异常 `YanHuangException`，通过 `getKind()` 区分：

- `INVALID_CONFIGURATION`：配置参数缺失或非法
- `INVALID_URL` / `INVALID_RESPONSE`：URL 构造或响应异常
- `HTTP_STATUS`：非 2xx 状态码（`getStatusCode()`，例如 `401` 表示 `app_key` 与 `package_name` 校验失败）
- `API_ERROR`：HTTP 200 但业务 `code != 0` 或返回 `error`（`getApiCode()`）
- `DECODING`：响应或 WebSocket 事件 JSON 解析失败
- `TRANSPORT`：网络传输或 WebSocket 失败
- `INVALID_EVENT`：事件为空、名称、批量大小或 KV key 不符合 SDK 校验
- `EVENT_VALUE_TOO_LARGE`：单个事件 value 序列化后超过 10 MiB

## 合规性要求

- 所有 SDK 功能在 `requestPrivacy(...)` 成功或显式调用 `setPrivacy(context, true, policyVersion)` 前均抛出/回调 `PRIVACY_NOT_AGREED`，包括配置读取、分组配置、设备注册、心跳、埋点上传和 WebSocket 订阅。
- `requestPrivacy(activity, title, message, callback)` 会由 SDK 弹出同意/不同意授权框；同意后保存 Application Context，并注册 DeviceProfileProvider。
- `brand`、`model`、`os`、`osVersion`、`appVersion` 在配置读取、设备注册、心跳和埋点上报前都会通过 `DeviceProfile.fromContext(context)` 实时读取，不使用过期缓存。
- 如宿主 App 已有隐私弹窗，可调用 `setPrivacy(context, true, policyVersion)` 或使用自定义 `DeviceProfileProvider` 将 SDK 打开。
- 用户撤回授权时调用 `setPrivacy(false)`，SDK 会清除 provider 和设备档案并阻止后续请求。
- `registerDevice(true)` 才会持久化设备记录；SDK 不会在 `fetchConfig` / `fetchGroupConfig` 中自动注册设备。
- `reportEvents` 仅允许向已注册且未禁用的设备上报；调用前应在 App 隐私弹窗中获得用户授权。
- 建议只采集业务必需字段，并在隐私政策中说明 `device_id`、设备型号、系统版本、应用版本与埋点属性的用途和保留期。
- 用户撤回授权或删除数据时，SDK 应停止后续上报，并由服务端管理员执行禁用、软删除或 `hard=true` 硬删除。

## 测试

```bash
cd sdk/android
ANDROID_HOME="$HOME/Library/Android/sdk" ./gradlew test
```

测试使用 JUnit 4 与 OkHttp `MockWebServer`，覆盖 URL 构造、同步/异步配置请求、分组配置与实验信息、HTTP/API/解析/传输错误、WebSocket 事件与异常消息处理。
