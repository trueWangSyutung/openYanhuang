# 贡献指南

欢迎为炎黄提交 Issue、Pull Request 和改进建议。

## 开始之前

1. Fork 仓库并创建主题分支，例如 `feat/device-metrics`。
2. 本地安装 Go、Node.js、Xcode/Swift（macOS）和 Android SDK。
3. 修改接口时同步更新 `docs/API.md`；修改部署行为时同步更新 `docs/DEPLOYMENT.md`。

## 本地验证

```bash
make check
make test-frontend

cd frontend
CI=true npm run build

cd ../sdk/ios
swift test

cd ../android
ANDROID_HOME=/path/to/android-sdk ./gradlew test assembleRelease
```

## 提交规范

建议采用 Conventional Commits：

- `feat:` 新增能力
- `fix:` 缺陷修复
- `docs:` 文档变更
- `refactor:` 不改变外部行为的重构
- `test:` 测试补充
- `chore:` 构建、依赖或流程调整

## Pull Request 检查项

- [ ] 后端 `make check` 通过
- [ ] 前端测试与生产构建通过
- [ ] 受影响 SDK 的测试通过
- [ ] API、部署和 SDK 文档同步更新
- [ ] 不提交 `.env`、密钥、证书、MaxMind `.mmdb`、构建产物
- [ ] 数据库变更包含自动迁移说明，并评估分区/索引影响

## 问题反馈

请优先提供：

- 运行版本与部署方式
- 复现步骤与期望行为
- 相关请求 ID（`X-Request-ID`）或脱敏后的日志
- 浏览器/客户端环境
