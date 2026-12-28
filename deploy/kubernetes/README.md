# Kubernetes 部署说明

部署前请先创建 `yanhuang-secrets` Secret，不要把真实凭据写入仓库或 YAML 文件。清单包含 API、PostgreSQL/Redis 与基于 `Dockerfile.frontend` 构建的前端 Deployment/Service/Ingress。

```bash
kubectl create secret generic yanhuang-secrets \
  --from-literal=postgres-password='<POSTGRES_PASSWORD>' \
  --from-literal=database-dsn='host=yanhuang-postgres user=yanhuang password=<POSTGRES_PASSWORD> dbname=yanhuang port=5432 sslmode=disable TimeZone=Asia/Shanghai' \
  --from-literal=jwt-secret='<JWT_SECRET>' \
  --from-literal=encryption-key='<SECURITY_ENCRYPTION_KEY>'
```

- `<JWT_SECRET>` 至少 32 位随机字符串，可用 `openssl rand -hex 32` 生成
- 如使用 IP 地理定向，先准备包含 `geoip.mmdb` 的 PVC：

```bash
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: yanhuang-geoip
spec:
  accessModes:
    - ReadWriteMany
  resources:
    requests:
      storage: 1Gi
EOF
```

- `<SECURITY_ENCRYPTION_KEY>` 建议由 `openssl rand -base64 32` 生成，用于 TOTP 与通知 Secret；不要把密钥写入 YAML
- 如开放设备注册与埋点上报，建议在 `api-deployment.yaml` 中补充 `YANHUANG_SERVER_MAX_BODY_SIZE_MB=20`、`YANHUANG_TELEMETRY_MAX_EVENT_VALUE_BYTES=10485760`、`YANHUANG_TELEMETRY_EVENT_RETENTION_DAYS=90` 等非敏感配置；Ingress/反向代理的 `proxy-body-size` 需同步大于该限制
- 将 `api-deployment.yaml` 中的 `image` 替换为带明确版本/构建号的镜像地址
- 依次应用：

```bash
docker build -t <REGISTRY>/yanhuang-api:<TAG> .
docker build -f Dockerfile.frontend -t <REGISTRY>/yanhuang-frontend:<TAG> .
docker push <REGISTRY>/yanhuang-api:<TAG>
docker push <REGISTRY>/yanhuang-frontend:<TAG>
```

将两个清单中的 `image` 替换为带明确版本/构建号的地址，然后依次应用：

```bash
kubectl apply -f deploy/kubernetes/database-deployment.yaml
kubectl apply -f deploy/kubernetes/api-deployment.yaml
kubectl apply -f deploy/kubernetes/frontend-deployment.yaml
```

- Ingress 默认保留完整 `/api/v1` 路径；若需要 HTTPS，请在集群中配置证书与 TLS 终止
