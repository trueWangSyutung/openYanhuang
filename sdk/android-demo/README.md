# YanHuang Android Demo（Jetpack Compose）

标准商城业务演示应用，使用 Kotlin + Jetpack Compose + Material 3，演示：

- 首次启动隐私授权
- 每次请求实时采集 DeviceProfile
- 远程配置拉取与本地缓存
- AB 实验变体展示
- 商品浏览、加入购物车、提交订单
- KV 事件埋点
- 订单转化实验指标上报
- 设备注册与心跳
- 配置/事件日志查看

## 工程结构

```text
app/src/main/java/com/yanhuang/sdk/demo/
├── DemoApplication.kt
├── DemoViewModel.kt
├── MainActivity.kt
├── data/
│   ├── DemoRepository.kt
│   └── Models.kt
└── ui/
    ├── DemoApp.kt
    ├── Routes
    ├── components/
    ├── cart/
    ├── home/
    ├── product/
    ├── products/
    ├── profile/
    └── theme/
```

## 配置

复制示例文件：

```bash
cp demo.properties.example demo.properties
```

填写：

```properties
yanhuang.serverUrl=http://43.155.171.192
yanhuang.projectId=项目 UUID
yanhuang.environment=production
yanhuang.groupCode=demo_config
yanhuang.appKey=应用 App Key
yanhuang.packageName=com.yanhuang.sdk.demo
yanhuang.experimentId=实验 UUID
```

`demo.properties` 已被 Git 忽略，不能提交 App Key。

## 构建

```bash
cd sdk/android
ANDROID_HOME=/path/to/android-sdk ./gradlew assembleRelease

cd ../android-demo
ANDROID_HOME=/path/to/android-sdk ./gradlew assembleDebug
```

Debug APK：

```text
app/build/outputs/apk/debug/app-debug.apk
```

## 网络说明

- Demo 已声明 `android.permission.INTERNET`，这是安装时权限，无需运行时申请。
- 网络安全配置允许访问 `http://43.155.171.192` 以及模拟器本机地址。
- Debug 构建允许测试用明文 HTTP；Release 仅允许配置中的演示服务器。
- 真机必须能够访问服务器端口 80；API 通过 Nginx 代理到服务器本机 `127.0.0.1:9000`。

## 业务流程

1. 首页完成隐私授权。
2. SDK 自动注册设备并发送心跳。
3. 拉取 `demo_config` 配置组。
4. 命中 AB 实验后记录 Variant ID。
5. 用户浏览商品、加入购物车并提交订单。
6. 每一步上报 KV 事件。
7. 订单完成后以 `order_id` 作为幂等 `report_id` 上报 `demo_conversion` 指标。
