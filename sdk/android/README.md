# YanHuang Android SDK

与当前 YanHuang 后端配置接口对齐的轻量 Android Library，使用 OkHttp 实现 HTTP 与 WebSocket，支持获取项目配置、分组配置（含 AB 实验变体）以及订阅配置变更事件。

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

```java
DeviceProfile deviceProfile = DeviceProfile.builder(deviceId)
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

后端当前只实现了配置读取与 WebSocket 推送接口；设备注册、埋点上报等能力尚未提供，本 SDK 不包含对应方法。

## 错误处理

请求与订阅错误统一为受检异常 `YanHuangException`，通过 `getKind()` 区分：

- `INVALID_CONFIGURATION`：配置参数缺失或非法
- `INVALID_URL` / `INVALID_RESPONSE`：URL 构造或响应异常
- `HTTP_STATUS`：非 2xx 状态码（`getStatusCode()`，例如 `401` 表示 `app_key` 与 `package_name` 校验失败）
- `API_ERROR`：HTTP 200 但业务 `code != 0` 或返回 `error`（`getApiCode()`）
- `DECODING`：响应或 WebSocket 事件 JSON 解析失败
- `TRANSPORT`：网络传输或 WebSocket 失败

## 测试

```bash
cd sdk/android
ANDROID_HOME="$HOME/Library/Android/sdk" ./gradlew test
```

测试使用 JUnit 4 与 OkHttp `MockWebServer`，覆盖 URL 构造、同步/异步配置请求、分组配置与实验信息、HTTP/API/解析/传输错误、WebSocket 事件与异常消息处理。
