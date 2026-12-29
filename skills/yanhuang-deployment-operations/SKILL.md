---
name: yanhuang-deployment-operations
description: Help users deploy and operate YanHuang with Docker Compose, Ubuntu binaries, Nginx, Kubernetes, PostgreSQL, Redis, TLS, Prometheus, OpenTelemetry, backups, upgrades and health checks. Use for self-hosting and operations questions.
---

# YanHuang Deployment and Operations

## Overview

Guide a safe self-hosted deployment and ongoing operations workflow.

## Deployment Choices

| Scenario | Method |
| --- | --- |
| evaluation | Docker Compose |
| single Ubuntu server | binary + systemd + Nginx |
| production cluster | Kubernetes |

## Required Services

- PostgreSQL 16
- Redis 7
- HTTPS reverse proxy
- Nginx or an equivalent gateway
- Prometheus and OpenTelemetry collector when observability is enabled

## Security Baseline

- Bind PostgreSQL and Redis to private addresses.
- Use HTTPS and HSTS.
- Keep the API on a loopback port behind Nginx.
- Configure cloud security groups for 80/443 only.
- Set environment file permissions to `600`.
- Enable TOTP for administrators.
- Rotate JWT, encryption keys and App Secrets on a schedule.
- Never commit real DSNs, keys or credentials.

## Health Checks

```bash
curl -fsS https://your-domain/health
systemctl status yanhuang
journalctl -u yanhuang -n 100 --no-pager
nginx -t
```

## Upgrade Process

1. Back up PostgreSQL and configuration.
2. Stop or drain old instances.
3. Deploy the new binary or image.
4. Run migrations through the service startup process.
5. Verify `/health`, login, configuration fetch and event upload.
6. Monitor latency, error rate and database connections.
7. Keep the previous artifact available for rollback.

## Data Operations

- Configure event retention.
- Configure audit-log retention.
- Create a read-only analytics role.
- Test backup restore before production.
- Review export and deletion permissions regularly.
