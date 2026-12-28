# Ubuntu 二进制部署

本方案面向已有 PostgreSQL、Redis、Nginx 的 Ubuntu 服务器。前端静态资源发布到现有端口 80，后端 API 仅监听服务器本机，通过 Nginx 片段反向代理。

## 目录约定

```text
/opt/yanhuang/bin/yanhuang             后端二进制
/etc/yanhuang/yanhuang.env             环境变量与密钥，权限 600
/var/www/html                          复用现有 Nginx 端口 80 的前端根目录
/etc/nginx/snippets/yanhuang-api.conf  API/WebSocket 反代片段
```

## 前置条件

- Ubuntu 22.04/24.04 x86_64
- PostgreSQL 可访问 `127.0.0.1:5432`
- Redis 可访问 `127.0.0.1:6379`
- Nginx 已监听端口 80
- SSH 免密访问部署服务器

## 部署

```bash
export YANHUANG_DEPLOY_HOST=服务器IP
export YANHUANG_DEPLOY_USER=root
./deploy/binary/deploy.sh
```

首次部署时若环境文件不存在，脚本会生成 JWT 和加密密钥，但数据库密码仍为 `CHANGE_ME`。需先在服务器创建数据库与账号，并编辑 `/etc/yanhuang/yanhuang.env`：

```bash
ssh root@SERVER
createdb -U postgres yanhuang
psql -U postgres -c "CREATE ROLE yanhuang LOGIN PASSWORD '强密码'"
psql -U postgres -c "GRANT ALL PRIVILEGES ON DATABASE yanhuang TO yanhuang"
vi /etc/yanhuang/yanhuang.env
systemctl restart yanhuang
```

## 端口模型

- `9000`：后端 API，仅应作为 `127.0.0.1` 内部端口使用
- `80`：现有 Nginx 提供前端，并通过 `snippets/yanhuang-api.conf` 代理：
  - `/api/`
  - `/api/v1/ws/`
  - `/health`

## 服务管理

```bash
systemctl status yanhuang
journalctl -u yanhuang -f
systemctl restart yanhuang
```

## 更新

重新执行 `deploy.sh` 会覆盖二进制、同步前端并重启服务。建议更新前备份：

```bash
pg_dump -U yanhuang yanhuang | gzip > /var/backups/yanhuang-$(date +%F).sql.gz
```

## 初始化演示资源

```bash
python3 deploy/binary/provision-demo.py
```

脚本会创建或复用 `demo` 项目、三套环境、`demo_config` 配置组、配置项、Android Demo App、IP 地址组和 AB 实验，并将 App Key 写入本地被 Git 忽略的 `sdk/android-demo/demo.properties`。

## 验证

```bash
curl http://SERVER_IP/health
curl -X POST http://SERVER_IP/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin"}'
```

默认管理员首次登录必须修改密码。修改密码后旧 Token 会失效，需要重新登录。

## 安全要求

- 不要将后端 API 直接暴露到公网端口。
- `YANHUANG_SERVER_ALLOWED_ORIGINS` 应设置为实际站点地址，例如 `http://SERVER_IP`。
- Nginx 为可信反代时保持 `YANHUANG_SERVER_TRUSTED_PROXIES=127.0.0.1`。
- 生产环境应配置 TLS，并将允许来源改为 `https://DOMAIN`。
- 定期轮换 JWT Secret、加密密钥和数据库密码。
