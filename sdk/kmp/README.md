# YanHuang Kotlin Multiplatform SDK

共享 iOS 与 Android 业务逻辑的 KMP SDK，支持云配置、实验指标和隐私门控事件上报。

## 目标平台

- Android SDK 24 及以上
- iOS 13 及以上
- JVM 用于桌面和服务器场景
- Ktor Client：Android/JVM 使用 OkHttp，iOS 使用 Darwin

## 公共接口

```text
YanHuangConfiguration
YanHuangKmpClient
DeviceProfile
DeviceProfileProvider
TrackEvent
ExperimentMetricInput
ConfigUpdateEvent
ConfigSnapshot
GroupConfigSnapshot
ExperimentInfo
DeviceResponse
EventReportResult
ExperimentMetricResult
YanHuangException
YanHuangErrorCode
```

## 主要 API

```text
isPrivacyAgreed
privacyPolicyVersion
setPrivacy(agreed, policyVersion, deviceProfile, provider)
effectiveDeviceProfile()
suspend fetchConfig()
suspend fetchGroupConfig(groupCode)
suspend registerDevice(consent)
suspend heartbeat()
suspend reportEvents(events)
suspend reportExperimentMetric(input)
observeConfigUpdates(token): Flow<ConfigUpdateEvent>
close()
```

## 隐私门控

```kotlin
val configuration = YanHuangConfiguration(
    baseUrl = "https://config.example.com",
    projectId = projectId,
    environment = "prod",
    appKey = appKey,
    packageName = packageName,
    deviceProfile = DeviceProfile(deviceId = deviceId),
)

val client = YanHuangKmpClient(configuration)

client.setPrivacy(
    agreed = true,
    policyVersion = "2026-12-29",
    provider = DeviceProfileProvider { currentProfile() },
)
```

未同意时所有配置、设备、事件和实验接口都会在本地拒绝执行。

## 权限

- Android：宿主应用声明 `android.permission.INTERNET`；网络类型统计可选 `ACCESS_NETWORK_STATE`。
- iOS：生产环境必须启用 HTTPS；SDK 不申请位置、通讯录、相册、麦克风、相机或广告标识权限。
- SDK 不会主动读取 IMEI、IDFA、MAC、Android ID 或序列号。设备标识由宿主应用提供并负责合规用途。

## 构建

```bash
./gradlew jvmTest
./gradlew assembleRelease
./gradlew compileKotlinIosSimulatorArm64
```

## 埋点限制

- 每个事件 value 序列化后最大 10 MiB。
- 单次最多 100 个事件。
- 每个事件最多 100 个属性。
- SDK 本地完成校验，超限不发送网络请求。
