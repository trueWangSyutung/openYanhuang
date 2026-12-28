#!/bin/bash

# 炎黄云配置平台 - 宝塔部署脚本
# 使用方法: bash deploy.sh

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

# 配置信息
APP_NAME="yanhuang"
APP_DIR="/www/server/${APP_NAME}"
GO_VERSION="1.22"
NODE_VERSION="18"

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}  炎黄云配置平台 - 宝塔部署脚本${NC}"
echo -e "${GREEN}========================================${NC}"

# 检查是否为root用户
if [ "$EUID" -ne 0 ]; then
    echo -e "${RED}请使用 root 用户运行此脚本${NC}"
    exit 1
fi

# 检查宝塔面板
if ! command -v bt &> /dev/null; then
    echo -e "${RED}未检测到宝塔面板，请先安装宝塔面板${NC}"
    echo -e "${YELLOW}安装命令: curl -sSO https://download.bt.cn/install/install_panel.sh && bash install_panel.sh${NC}"
    exit 1
fi

echo -e "${YELLOW}[1/8] 创建项目目录...${NC}"
mkdir -p ${APP_DIR}
mkdir -p ${APP_DIR}/logs
mkdir -p ${APP_DIR}/frontend
mkdir -p /etc/${APP_NAME}

echo -e "${YELLOW}[2/8] 安装 Go 环境...${NC}"
if ! command -v go &> /dev/null; then
    cd /tmp
    wget -q https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz
    rm -rf /usr/local/go
    tar -C /usr/local -xzf go${GO_VERSION}.linux-amd64.tar.gz
    echo 'export PATH=$PATH:/usr/local/go/bin' >> /etc/profile
    echo 'export GOPATH=/www/server/go' >> /etc/profile
    source /etc/profile
    rm -f go${GO_VERSION}.linux-amd64.tar.gz
    echo -e "${GREEN}Go ${GO_VERSION} 安装完成${NC}"
else
    echo -e "${GREEN}Go 已安装: $(go version)${NC}"
fi

echo -e "${YELLOW}[3/8] 安装 Node.js 环境...${NC}"
if ! command -v node &> /dev/null; then
    curl -fsSL https://rpm.nodesource.com/setup_${NODE_VERSION}.x | bash -
    yum install -y nodejs
    echo -e "${GREEN}Node.js ${NODE_VERSION} 安装完成${NC}"
else
    echo -e "${GREEN}Node.js 已安装: $(node -v)${NC}"
fi

echo -e "${YELLOW}[4/8] 编译后端程序...${NC}"
cd ${APP_DIR}

# 如果有源代码则编译，否则跳过
if [ -f "go.mod" ]; then
    go mod tidy
    CGO_ENABLED=0 GOOS=linux go build -o ${APP_NAME} ./cmd/server
    echo -e "${GREEN}后端程序编译完成${NC}"
else
    echo -e "${YELLOW}未找到源代码，跳过编译（请手动上传编译好的二进制文件）${NC}"
fi

echo -e "${YELLOW}[5/8] 构建前端...${NC}"
if [ -d "frontend/src" ]; then
    cd ${APP_DIR}/frontend
    npm install
    npm run build
    echo -e "${GREEN}前端构建完成${NC}"
else
    echo -e "${YELLOW}未找到前端源代码，跳过构建（请手动上传构建好的前端文件）${NC}"
fi

echo -e "${YELLOW}[6/8] 创建配置文件...${NC}"
if [ ! -f "/etc/${APP_NAME}/config.yaml" ]; then
    cat > /etc/${APP_NAME}/config.yaml << EOF
server:
  port: 8080
  mode: release
  max_body_size_mb: 20

database:
  dsn: "host=127.0.0.1 user=yanhuang password=YOUR_PASSWORD dbname=yanhuang port=5432 sslmode=disable TimeZone=Asia/Shanghai"

redis:
  addr: "127.0.0.1:6379"
  password: ""
  db: 0

jwt:
  secret: "$(openssl rand -hex 32)"
  expiration: 24

security:
  encryption_key: "$(openssl rand -base64 32)"

geoip:
  database_path: "/var/lib/yanhuang/geoip.mmdb"
  cache_ttl: 300

observability:
  prometheus_enabled: true
  otel_endpoint: ""
  otel_service_name: yanhuang-api

telemetry:
  online_threshold_minutes: 5
  event_retention_days: 90
  max_event_value_bytes: 10485760
  max_events_per_batch: 100
EOF
    echo -e "${GREEN}配置文件已创建: /etc/${APP_NAME}/config.yaml${NC}"
    echo -e "${YELLOW}请根据实际情况修改配置文件${NC}"
else
    echo -e "${GREEN}配置文件已存在，跳过创建${NC}"
fi

echo -e "${YELLOW}[7/8] 创建 systemd 服务...${NC}"
cat > /etc/systemd/system/${APP_NAME}.service << EOF
[Unit]
Description=YanHuang Cloud Config Platform
After=network.target postgresql.service redis.service

[Service]
Type=simple
User=root
WorkingDirectory=${APP_DIR}
ExecStart=${APP_DIR}/${APP_NAME}
Restart=always
RestartSec=5
LimitNOFILE=65536
Environment=GIN_MODE=release

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
echo -e "${GREEN}systemd 服务创建完成${NC}"

echo -e "${YELLOW}[8/8] 创建管理脚本...${NC}"
cat > ${APP_DIR}/manage.sh << 'EOF'
#!/bin/bash

APP_NAME="yanhuang"

case "$1" in
    start)
        echo "启动 ${APP_NAME}..."
        systemctl start ${APP_NAME}
        systemctl status ${APP_NAME} --no-pager
        ;;
    stop)
        echo "停止 ${APP_NAME}..."
        systemctl stop ${APP_NAME}
        ;;
    restart)
        echo "重启 ${APP_NAME}..."
        systemctl restart ${APP_NAME}
        systemctl status ${APP_NAME} --no-pager
        ;;
    status)
        systemctl status ${APP_NAME} --no-pager
        ;;
    logs)
        journalctl -u ${APP_NAME} -f
        ;;
    *)
        echo "使用方法: $0 {start|stop|restart|status|logs}"
        exit 1
        ;;
esac
EOF

chmod +x ${APP_DIR}/manage.sh
echo -e "${GREEN}管理脚本创建完成${NC}"

echo ""
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}  部署完成！${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo -e "${YELLOW}后续步骤：${NC}"
echo -e "1. 安装 PostgreSQL 和 Redis（可通过宝塔面板安装）"
echo -e "2. 创建数据库: createdb -U postgres yanhuang"
echo -e "3. 修改配置文件: /etc/${APP_NAME}/config.yaml"
echo -e "4. 上传编译好的程序和前端文件"
echo -e "5. 启动服务: ${APP_DIR}/manage.sh start"
echo -e "6. 配置 Nginx 反向代理（配置文件见 nginx.conf）"
echo ""
echo -e "${YELLOW}默认管理员账号: admin / admin${NC}"
echo -e "${YELLOW}首次登录请立即修改密码！${NC}"
echo ""
echo -e "管理命令:"
echo -e "  启动: ${APP_DIR}/manage.sh start"
echo -e "  停止: ${APP_DIR}/manage.sh stop"
echo -e "  重启: ${APP_DIR}/manage.sh restart"
echo -e "  状态: ${APP_DIR}/manage.sh status"
echo -e "  日志: ${APP_DIR}/manage.sh logs"