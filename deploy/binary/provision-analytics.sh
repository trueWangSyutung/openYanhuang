#!/usr/bin/env bash
# Provision the read-only analytics role used by YANHUANG_ANALYTICS_DATABASE_DSN.
# Safe to re-run. Grants existing tables and sets default privileges for the
# application role so future day-partitions (device_events, experiment_metric_reports)
# are automatically readable. Never prints the generated password.
set -euo pipefail

DB_NAME="${YANHUANG_ANALYTICS_DB_NAME:-yanhuang}"
ANALYTICS_ROLE="${YANHUANG_ANALYTICS_ROLE:-yanhuang_analytics}"
APP_ROLE="${YANHUANG_APP_DB_ROLE:-yanhuang}"
ENV_FILE="${YANHUANG_ENV_FILE:-/etc/yanhuang/yanhuang.env}"

if [[ "${EUID:-$(id -u)}" -ne 0 ]]; then
  echo "Run as root (or via sudo) to write $ENV_FILE and manage PostgreSQL." >&2
  exit 1
fi

umask 077

# Generate a fresh password, apply it, and record the DSN in the env file.
ANALYTICS_PASSWORD="$(openssl rand -base64 24 | tr -d '/+=' | cut -c1-28)"

psql_run() {
  sudo -u postgres psql -v ON_ERROR_STOP=1 -q "$@"
}

python3 - "$ANALYTICS_ROLE" "$APP_ROLE" "$ANALYTICS_PASSWORD" "$DB_NAME" "$ENV_FILE" <<'PY' | psql_run -d "$DB_NAME"
import re, sys
role, app_role, password, db_name, env_path = sys.argv[1:6]
def q(value):
    return value.replace("'", "''")
print(f"""
DO $$ BEGIN
  IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = '{q(role)}') THEN
    CREATE ROLE {role} LOGIN PASSWORD '{q(password)}';
  ELSE
    ALTER ROLE {role} WITH LOGIN PASSWORD '{q(password)}';
  END IF;
END $$;
ALTER ROLE {role} SET statement_timeout = '5s';
ALTER ROLE {role} SET default_transaction_read_only = on;
GRANT CONNECT ON DATABASE {db_name} TO {role};
GRANT USAGE ON SCHEMA public TO {role};
GRANT SELECT ON ALL TABLES IN SCHEMA public TO {role};
ALTER DEFAULT PRIVILEGES FOR ROLE {app_role} IN SCHEMA public GRANT SELECT ON TABLES TO {role};
""")

text = open(env_path).read() if __import__('os').path.exists(env_path) else ''
dsn = f'YANHUANG_ANALYTICS_DATABASE_DSN="postgres://{role}:{password}@127.0.0.1:5432/{db_name}?sslmode=disable"'
lines = text.splitlines()
for i, line in enumerate(lines):
    if line.startswith("YANHUANG_ANALYTICS_DATABASE_DSN="):
        lines[i] = dsn
        break
else:
    lines.append(dsn)
open(env_path, 'w').write('\n'.join(lines) + '\n')
PY

echo "Analytics role '$ANALYTICS_ROLE' provisioned; DSN written to $ENV_FILE."
echo "Restart the service to pick it up: systemctl restart yanhuang"
