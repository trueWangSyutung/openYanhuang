# YanHuang Android Demo

演示 SDK 的核心接入流程：

1. 用户协议/隐私政策授权。
2. 实时采集 Android DeviceProfile。
3. 获取项目配置。
4. 获取分组配置与 AB 实验变体。
5. 注册设备并发送心跳。
6. 上报 KV 埋点事件。
7. 使用实验变体上报指标。

## 构建

确保已经生成 SDK AAR：

```bash
cd sdk/android
ANDROID_HOME=/path/to/android-sdk ./gradlew assembleRelease
```

构建 Demo：

```bash
cd sdk/android-demo
ANDROID_HOME=/path/to/android-sdk ./gradlew assembleDebug
```

APK：

```text
app/build/outputs/apk/debug/app-debug.apk
```

安装到设备：

```bash
adb install -r app/build/outputs/apk/debug/app-debug.apk
```

## 配置

- 默认 Server：`http://43.155.171.192`（使用服务器上现有端口 80 的 API/WebSocket 代理）
- Android 模拟器连接宿主机本地服务时可改为 `http://10.0.2.2:9000`
- 真机通过公网部署地址使用时保持默认值，并确保设备允许目标网络；生产环境建议使用 HTTPS
- 填写管理后台创建项目后得到的 Project ID、Environment、App Key、Package Name
- 首次点击“授权”，同意后才允许 SDK 请求接口
- 点击“分组”会缓存命中的 experiment/variant，用于后续“实验指标”

## 安全说明

Demo 不存储 App Secret，只使用 App Key 和包名校验配置接口。设备 ID 默认通过 `DeviceProfile.fromContext()` 实时读取；可通过输入框覆盖，便于测试数据删除与匿名化流程。
