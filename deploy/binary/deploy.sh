#!/usr/bin/env bash
set -euo pipefail

HOST="${YANHUANG_DEPLOY_HOST:-43.155.171.192}"
SSH_USER="${YANHUANG_DEPLOY_USER:-root}"
SSH_TARGET="${SSH_USER}@${HOST}"
REMOTE_ROOT="/opt/yanhuang"
WEB_ROOT="${YANHUANG_DEPLOY_WEB_ROOT:-/var/www/html}"
ENV_FILE="/etc/yanhuang/yanhuang.env"
API_PORT="${YANHUANG_DEPLOY_API_PORT:-9000}"
ORIGIN="${YANHUANG_DEPLOY_ORIGIN:-http://${HOST}}"
BUILD_DIR="dist/deploy"

mkdir -p "$BUILD_DIR"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$BUILD_DIR/yanhuang-linux-amd64" ./cmd/server

(
  cd frontend
  PUBLIC_URL=/admin REACT_APP_API_BASE=/api/v1 CI=true npm run build
)

ssh "$SSH_TARGET" "mkdir -p '$REMOTE_ROOT/bin' '/etc/yanhuang' '$WEB_ROOT/admin' /etc/nginx/snippets"
scp "$BUILD_DIR/yanhuang-linux-amd64" "$SSH_TARGET:$REMOTE_ROOT/bin/yanhuang.new"
scp deploy/binary/yanhuang.service "$SSH_TARGET:/tmp/yanhuang.service"
rsync -az --delete --exclude '.well-known' --exclude 'yanhuang-backup-*' website/ "$SSH_TARGET:$WEB_ROOT/"
rsync -az --delete frontend/build/ "$SSH_TARGET:$WEB_ROOT/admin/"
scp deploy/binary/nginx-api-snippet.conf "$SSH_TARGET:/etc/nginx/snippets/yanhuang-api.conf"

ssh "$SSH_TARGET" \
  "REMOTE_ROOT='$REMOTE_ROOT' WEB_ROOT='$WEB_ROOT' ENV_FILE='$ENV_FILE' API_PORT='$API_PORT' ORIGIN='$ORIGIN' bash -s" <<'REMOTE'
set -eu
umask 077
install -m 0755 "$REMOTE_ROOT/bin/yanhuang.new" "$REMOTE_ROOT/bin/yanhuang"
rm -f "$REMOTE_ROOT/bin/yanhuang.new"

if [ ! -f "$ENV_FILE" ]; then
  cat > "$ENV_FILE" <<EOF
YANHUANG_DATABASE_DSN=host=127.0.0.1 user=yanhuang password=CHANGE_ME dbname=yanhuang port=5432 sslmode=disable TimeZone=Asia/Shanghai
YANHUANG_REDIS_ADDR=127.0.0.1:6379
YANHUANG_JWT_SECRET=$(openssl rand -hex 32)
YANHUANG_SECURITY_ENCRYPTION_KEY=$(openssl rand -base64 32)
YANHUANG_SERVER_PORT=$API_PORT
YANHUANG_SERVER_MODE=release
YANHUANG_SERVER_ALLOWED_ORIGINS=$ORIGIN
YANHUANG_SERVER_TRUSTED_PROXIES=127.0.0.1
YANHUANG_OBSERVABILITY_PROMETHEUS_ENABLED=true
EOF
  echo "Generated $ENV_FILE; replace CHANGE_ME and create the yanhuang database before first startup."
fi

if ! grep -qF 'include snippets/yanhuang-api.conf;' /etc/nginx/sites-available/default; then
  cp -a /etc/nginx/sites-available/default "/etc/nginx/sites-available/default.bak.$(date +%Y%m%d-%H%M%S)"
  python3 - <<'PY'
from pathlib import Path

path = Path('/etc/nginx/sites-available/default')
text = path.read_text()
needle = '\tserver_name _;\n'
replacement = needle + '\n\tinclude snippets/yanhuang-api.conf;\n'
if needle not in text:
    raise SystemExit('default server_name marker not found')
path.write_text(text.replace(needle, replacement, 1))
PY
fi

chmod -R a+rX "$WEB_ROOT"
cp /tmp/yanhuang.service /etc/systemd/system/yanhuang.service
rm -f /tmp/yanhuang.service
systemctl daemon-reload
nginx -t
systemctl reload nginx
systemctl enable --now yanhuang
systemctl restart yanhuang
sleep 4
systemctl is-active yanhuang
REMOTE

echo "Website: $ORIGIN"
echo "Admin console: $ORIGIN/admin/"
echo "API/WebSocket proxied from $ORIGIN/api/ and $ORIGIN/api/v1/ws/ to 127.0.0.1:$API_PORT"
