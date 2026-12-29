# YanHuang Flutter SDK

Flutter 云配置、实验分组和隐私门控埋点 SDK。

## 支持平台

- Android 6.0 及以上，依赖应用 `INTERNET` 权限
- iOS 13 及以上
- iPadOS、macOS、Linux、Windows 的 WebSocket 和 HTTP 能力取决于 Flutter 运行环境

## 安装

```yaml
dependencies:
  yanhuang_sdk:
    git:
      url: https://github.com/trueWangSyutung/openYanhuang.git
      path: sdk/flutter
```

## 权限声明

SDK 自身不申请系统权限。宿主应用需要：

| 平台 | 权限 | 用途 | 是否必需 |
| --- | --- | --- | --- |
| Android | `android.permission.INTERNET` | HTTPS 配置拉取和事件上报 | 必需 |
| Android | `ACCESS_NETWORK_STATE` | 上报网络类型，仅用于优化 | 可选 |
| iOS | App Transport Security | 生产环境必须使用 HTTPS | 必需 |
| iOS | Local Network | 仅连接局域网调试服务时需要 | 可选 |

SDK 不自动读取广告标识符、通讯录、位置、相册、麦克风或摄像头。`DeviceProfile` 应由宿主应用依据隐私政策提供。

## 隐私门控

用户同意《用户协议》和《隐私政策》前不得调用任何采集、上传和下载接口：

```dart
final client = YanHuangClient(
  YanHuangConfiguration(
    baseUrl: 'https://config.example.com',
    projectId: projectId,
    environment: 'prod',
    appKey: appKey,
    packageName: 'com.example.app',
    deviceProfile: DeviceProfile(deviceId: deviceId),
  ),
);

client.setPrivacy(
  agreed: true,
  policyVersion: '2026-12-29',
  provider: () => currentDeviceProfile(),
);
```

同意撤销后，客户端会清除内存中的授权画像和提供者，并阻止后续 SDK 请求。

## 公共接口

### YanHuangConfiguration

```text
baseUrl
projectId
environment
appKey
packageName
deviceProfile
groupCode
apiBasePath
timeout
configUrl(profile, {groupCode})
deviceUrl(action)
experimentMetricUrl(experimentId)
webSocketUrl(token, profile)
```

### YanHuangClient

```text
isPrivacyAgreed
privacyPolicyVersion
setPrivacy(agreed, policyVersion, deviceProfile, provider)
effectiveDeviceProfile()
fetchConfig()
fetchGroupConfig({groupCode})
registerDevice({consent})
heartbeat()
reportEvents(events)
reportExperimentMetric(input)
observeConfigUpdates(token, onEvent, onError, onDone)
close()
```

## 埋点限制

- 每个事件 value 序列化后最大 10 MiB。
- 单次批量最大 100 个事件。
- 每个事件最大 100 个属性。
- 事件名长度最大 64，匹配 `[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}`。
- SDK 在本地超限即拒绝，不发起请求。

## 测试

```bash
flutter pub get
flutter test
```

若 Flutter 分析器在包含非 ASCII 的项目路径上出现分析服务异常，可使用短 ASCII 路径运行 `flutter analyze`。测试与构建不受影响。
