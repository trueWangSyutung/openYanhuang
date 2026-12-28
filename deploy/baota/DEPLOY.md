# 炎黄云配置平台 - 宝塔面板部署指南

> 设备注册、心跳、KV 埋点上报、10 MiB 事件值限制、按日分区与保留策略见 [docs/DEPLOYMENT.md](../../docs/DEPLOYMENT.md) 与 [docs/API.md](../../docs/API.md)。

## 环境要求

| 软件 | 版本要求 | 说明 |
|------|----------|------|
| 宝塔面板 | 7.x+ | 推荐最新版 |
| Go | 1.22+ | 后端编译 |
| Node.js | 18+ | 前端构建 |
| PostgreSQL | 14+ | 数据库 |
| Redis | 6+ | 缓存 |
| Nginx | 1.20+ | 反向代理 |

## 部署方式

支持两种部署方式：
1. **源码编译部署** - 适合开发环境
2. **二进制文件部署** - 适合生产环境（推荐）

---

## 方式一：二进制文件部署（推荐）

### 1. 准备工作

#### 1.1 在本地或CI服务器编译

```bash
# 编译后端
cd yanhuang
go mod tidy
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o yanhuang ./cmd/server

# 构建前端
cd frontend
npm ci
npm run build
```

#### 1.2 上传文件到服务器

将以下文件上传到服务器 `/www/server/yanhuang/` 目录：

```
/www/server/yanhuang/
├── yanhuang              # 后端二进制文件
├── manage.sh             # 管理脚本
└── frontend/
    └── build/            # 前端构建产物
        ├── index.html
        ├── static/
        └── ...
```

### 2. 安装依赖

#### 2.1 通过宝塔面板安装

1. 登录宝塔面板
2. 软件商店 → 安装 **PostgreSQL 14**
3. 软件商店 → 安装 **Redis 6**

#### 2.2 创建数据库

```bash
# 进入 PostgreSQL
sudo -u postgres psql

# 创建用户和数据库
CREATE USER yanhuang WITH PASSWORD 'your_password_here';
CREATE DATABASE yanhuang OWNER yanhuang;
GRANT ALL PRIVILEGES ON DATABASE yanhuang TO yanhuang;
\q
```

### 3. 配置应用

#### 3.1 创建配置文件

```bash
mkdir -p /etc/yanhuang /var/lib/yanhuang
cat > /etc/yanhuang/config.yaml << 'EOF'
server:
  port: 8080
  mode: release
  max_body_size_mb: 20

database:
  dsn: "host=127.0.0.1 user=yanhuang password=your_password_here dbname=yanhuang port=5432 sslmode=disable TimeZone=Asia/Shanghai"

redis:
  addr: "127.0.0.1:6379"
  password: ""
  db: 0

jwt:
  secret: "请替换为随机生成的密钥（至少32位）"
  expiration: 24

security:
  encryption_key: "请用 openssl rand -base64 32 生成"

geoip:
  database_path: "/var/lib/yanhuang/geoip.mmdb"
  cache_ttl: 300

observability:
  prometheus_enabled: true
  otel_endpoint: ""
  otel_service_name: "yanhuang-api"

telemetry:
  online_threshold_minutes: 5
  touch_throttle_seconds: 60
  event_retention_days: 90
  max_event_value_bytes: 10485760
  max_events_per_batch: 100
  max_properties_per_event: 100
EOF
```

```bash
chmod 600 /etc/yanhuang/config.yaml
mkdir -p /var/lib/yanhuang
# 将已下载的 MaxMind GeoLite2/GeoIP2 数据库放到：/var/lib/yanhuang/geoip.mmdb
```

#### 3.2 生成JWT密钥

```bash
openssl rand -hex 32
```

将输出的密钥替换配置文件中的 `jwt.secret`

### 4. 创建系统服务

```bash
cat > /etc/systemd/system/yanhuang.service << 'EOF'
[Unit]
Description=YanHuang Cloud Config Platform
After=network.target postgresql.service redis.service

[Service]
Type=simple
User=root
WorkingDirectory=/www/server/yanhuang
ExecStart=/www/server/yanhuang/yanhuang
Restart=always
RestartSec=5
LimitNOFILE=65536
Environment=GIN_MODE=release

[Install]
WantedBy=multi-user.target
EOF

# 重载 systemd
systemctl daemon-reload

# 启动服务
systemctl start yanhuang

# 设置开机自启
systemctl enable yanhuang

# 查看状态
systemctl status yanhuang
```

### 5. 创建管理脚本

```bash
cat > /www/server/yanhuang/manage.sh << 'EOF'
#!/bin/bash
case "$1" in
    start)
        systemctl start yanhuang
        systemctl status yanhuang --no-pager
        ;;
    stop)
        systemctl stop yanhuang
        ;;
    restart)
        systemctl restart yanhuang
        systemctl status yanhuang --no-pager
        ;;
    status)
        systemctl status yanhuang --no-pager
        ;;
    logs)
        journalctl -u yanhuang -f
        ;;
    *)
        echo "使用方法: $0 {start|stop|restart|status|logs}"
        exit 1
        ;;
esac
EOF

chmod +x /www/server/yanhuang/manage.sh
```

### 6. 配置 Nginx

#### 6.1 通过宝塔面板添加站点

1. 网站 → 添加站点
2. 填写域名
3. PHP版本选择"纯静态"

#### 6.2 配置反向代理

点击站点 → 设置 → 反向代理 → 添加反向代理

**代理名称**: `yanhuang-api`  
**目标URL**: `http://127.0.0.1:8080`  
**发送域名**: `$host`

#### 6.3 修改 Nginx 配置

点击站点 → 设置 → 配置文件。推荐直接使用仓库中的 `deploy/baota/nginx.conf`（已包含安全响应头、gzip、API 限流、静态资源缓存与 WebSocket 代理），替换其中的域名、目录与日志路径后保存。

以下为最小化示例：

```nginx
server
{
    listen 80;
    server_name your-domain.com;
    
    # 前端
    location / {
        root /www/server/yanhuang/frontend/build;
        index index.html;
        try_files $uri $uri/ /index.html;
    }
    
    # API
    location /api/ {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
    
    # WebSocket
    location /api/v1/ws/ {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 86400s;
    }
    
    access_log /www/wwwlogs/yanhuang-access.log;
    error_log /www/wwwlogs/yanhuang-error.log;
}
```

### 7. 访问测试

- 前端地址: `http://your-domain.com`
- API 地址: `http://your-domain.com/api/v1`
- 健康检查: `http://your-domain.com/health`

**默认管理员**: `admin / admin`（首次登录需修改密码）

---

## 方式二：源码编译部署

### 1. 安装 Go 环境

```bash
# 下载 Go
wget https://go.dev/dl/go1.22.linux-amd64.tar.gz

# 解压
rm -rf /usr/local/go && tar -C /usr/local -xzf go1.22.linux-amd64.tar.gz

# 配置环境变量
echo 'export PATH=$PATH:/usr/local/go/bin' >> /etc/profile
echo 'export GOPATH=/www/server/go' >> /etc/profile
source /etc/profile

# 验证
go version
```

### 2. 安装 Node.js 环境

```bash
curl -fsSL https://rpm.nodesource.com/setup_18.x | bash -
yum install -y nodejs
```

### 3. 下载源码

```bash
cd /www/server
git clone https://github.com/trueWangSyutung/openYanhuang.git yanhuang
cd yanhuang
```

### 4. 编译后端

```bash
go mod tidy
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o yanhuang ./cmd/server
```

### 5. 构建前端

```bash
cd frontend
npm ci
npm run build
cd ..
```

### 6. 后续步骤

按照方式一的步骤 2-7 继续操作

---

## SSL证书配置

### 申请SSL证书

1. 宝塔面板 → 网站 → 设置 → SSL
2. 选择 Let's Encrypt 免费证书
3. 勾选域名，点击申请

### 强制HTTPS

在 Nginx 配置中添加：

```nginx
server
{
    listen 80;
    server_name your-domain.com;
    return 301 https://$server_name$request_uri;
}

server
{
    listen 443 ssl;
    http2 on;
    server_name your-domain.com;
    
    ssl_certificate /www/server/panel/vhost/cert/your-domain.com/fullchain.pem;
    ssl_certificate_key /www/server/panel/vhost/cert/your-domain.com/privkey.pem;
    ssl_protocols TLSv1.2 TLSv1.3;
    
    # ... 其他配置
}
```

---

## 防火墙配置

### 开放端口

```bash
# 开放 80 和 443 端口
firewall-cmd --permanent --add-service=http
firewall-cmd --permanent --add-service=https
firewall-cmd --reload
```

### 宝塔面板安全组

如果使用云服务器，还需要在安全组中放行端口：
- 80 (HTTP)
- 443 (HTTPS)

---

## 常见问题

### 1. 数据库连接失败

检查 PostgreSQL 是否允许本地连接：

```bash
# 编辑 pg_hba.conf
vi /var/lib/pgsql/data/pg_hba.conf

# 确保有以下行
local   all   all   trust
host    all   all   127.0.0.1/32   md5

# 重启 PostgreSQL
systemctl restart postgresql
```

### 2. 端口被占用

```bash
# 查看端口占用
lsof -i :8080

# 杀死进程
kill -9 PID
```

### 3. 权限问题

```bash
# 确保二进制文件有执行权限
chmod +x /www/server/yanhuang/yanhuang

# 确保目录权限正确
chown -R root:root /www/server/yanhuang
```

### 4. 查看日志

```bash
# 查看应用日志
journalctl -u yanhuang -f

# 查看 Nginx 日志
tail -f /www/wwwlogs/yanhuang-error.log
```

---

## 管理命令

```bash
# 启动
/www/server/yanhuang/manage.sh start

# 停止
/www/server/yanhuang/manage.sh stop

# 重启
/www/server/yanhuang/manage.sh restart

# 查看状态
/www/server/yanhuang/manage.sh status

# 查看日志
/www/server/yanhuang/manage.sh logs
```

---

## 备份策略

### 数据库备份

```bash
# 创建备份脚本
cat > /www/server/yanhuang/backup.sh << 'EOF'
#!/bin/bash
DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_DIR="/www/backup/yanhuang"
mkdir -p $BACKUP_DIR

# 备份数据库
pg_dump -U yanhuang yanhuang | gzip > $BACKUP_DIR/db_$DATE.sql.gz

# 删除7天前的备份
find $BACKUP_DIR -name "*.sql.gz" -mtime +7 -delete
EOF

chmod +x /www/server/yanhuang/backup.sh

# 添加定时任务（每天凌晨3点）
echo "0 3 * * * /www/server/yanhuang/backup.sh" >> /var/spool/cron/root
```

### 配置文件备份

```bash
cp /etc/yanhuang/config.yaml /www/backup/yanhuang/config.yaml.bak
```