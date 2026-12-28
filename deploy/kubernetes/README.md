# Kubernetes 部署说明

部署前请先创建 `yanhuang-secrets` Secret，不要把真实凭据写入仓库或 YAML 文件：

```bash
kubectl create secret generic yanhuang-secrets \
  --from-literal=postgres-password='<POSTGRES_PASSWORD>' \
  --from-literal=database-dsn='host=yanhuang-postgres user=yanhuang password=<POSTGRES_PASSWORD> dbname=yanhuang port=5432 sslmode=disable TimeZone=Asia/Shanghai' \
  --from-literal=jwt-secret='<JWT_SECRET>'
```

- `<JWT_SECRET>` 至少 32 位随机字符串，可用 `openssl rand -hex 32` 生成
- 将 `api-deployment.yaml` 中的 `image` 替换为带明确版本/构建号的镜像地址
- 依次应用：

```bash
kubectl apply -f deploy/kubernetes/database-deployment.yaml
kubectl apply -f deploy/kubernetes/api-deployment.yaml
```

- Ingress 默认保留完整 `/api/v1` 路径；若需要 HTTPS，请在集群中配置证书与 TLS 终止
