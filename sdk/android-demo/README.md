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

先初始化演示资源（会弹出安全密码输入框）：

```bash
cd ../..
python3 deploy/binary/provision-demo.py
```

脚本会创建或复用：

- 项目：`demo`
- 环境：`production`、`staging`、`dev`
- 配置组：`demo_config`
- 配置项：`welcome_title`、`max_retry`、`enable_cache`、`theme`、`demo_feature_enabled`
- App：`com.yanhuang.sdk.demo`
- IP 地址组：`demo_local`
- AB 实验：`Demo 首页标题实验`

生成的 `sdk/android-demo/demo.properties` 包含 App Key，权限为 `600`，已被 Git 忽略。可复制 `demo.properties.example` 手动配置。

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

- 默认 Server：来自本地 `demo.properties`，当前部署为 `http://43.155.171.192`
- 未提供 `demo.properties` 时回退到 `http://43.155.171.192`
- Android 模拟器连接宿主机本地服务时可改为 `http://10.0.2.2:9000`
- 真机通过公网部署地址使用时保持默认值，并确保设备允许目标网络；生产环境建议使用 HTTPS
- 填写管理后台创建项目后得到的 Project ID、Environment、App Key、Package Name
- 首次点击“授权”，同意后才允许 SDK 请求接口
- 点击“分组”会缓存命中的 experiment/variant，用于后续“实验指标”

## 网络问题排查

- Demo 已声明 `android.permission.INTERNET`，该权限无需运行时申请。
- Android 9+ 默认阻止明文 HTTP。当前网络安全配置允许：
  - `http://43.155.171.192`
  - `http://localhost`
  - `http://127.0.0.1`
  - `http://10.0.2.2`
- Debug 包额外允许测试用明文 HTTP；Release 包只允许上述地址。
- 真机必须能够访问服务器公网地址，并确认腾讯云安全组放行端口 80。
- 修改 Server URL 后点击“拉取配置”，观察页面日志中的 `fetchConfig OK/FAIL`。

## 安全说明

Demo 不存储 App Secret，只使用 App Key 和包名校验配置接口。设备 ID 默认通过 `DeviceProfile.fromContext()` 实时读取；可通过输入框覆盖，便于测试数据删除与匿名化流程。
