# Deployment Guide

This guide describes how to deploy iDRAC Monitor Platform with Docker Compose, and how to run the backend and frontend locally for development.

## Prerequisites

- Docker 20.10 or later
- Docker Compose v2
- Git
- Network access from the backend services to the managed BMC/iDRAC addresses

For local development you also need:

- Go 1.23 or later
- Node.js 18 or later
- MySQL 8.0
- Redis 7

## Production Deployment

Clone the repository and enter the deployment directory:

```bash
git clone <your-repository-url> idrac
cd idrac/deploy
```

Create the environment file:

```bash
cp .env.example .env
```

Edit `.env` before the first startup. These values must be changed:

```env
MYSQL_ROOT_PASSWORD=replace_with_strong_root_password
MYSQL_PASSWORD=replace_with_strong_app_password
REDIS_PASSWORD=replace_with_strong_redis_password
JWT_SECRET=replace_with_long_random_jwt_secret
ENCRYPT_KEY=replace_this_32_byte_secret_key!
ADMIN_INIT_PASSWORD=replace_with_initial_admin_password
```

`ENCRYPT_KEY` must be exactly 32 ASCII characters. Keep it backed up. If it is lost or changed after data has been encrypted, existing encrypted credentials may no longer be readable.

Start all services:

```bash
docker compose up -d --build
```

Check service status and logs:

```bash
docker compose ps
docker compose logs -f idrac-admin
```

The default external entry points are:

| Service | Default port | Description |
| --- | ---: | --- |
| `idrac-web` | `80` | Web console |
| `idrac-admin` | `8080` | Backend API |
| `mysql` | `3306` | MySQL database |
| `redis` | `6379` | Redis and task queue |
| `victoria-metrics` | `8428` | Optional time-series storage |

In production, avoid exposing MySQL, Redis, and VictoriaMetrics directly to the public network. Put the web console behind HTTPS, and restrict backend/BMC access with firewall rules.

## Time-Series Storage

The platform can store monitoring metrics in MySQL or VictoriaMetrics.

Use MySQL:

```env
TSDB_DRIVER=mysql
```

Use VictoriaMetrics:

```env
TSDB_DRIVER=victoria
VICTORIA_BASE_URL=http://victoria-metrics:8428
```

After changing these values, restart the backend services:

```bash
docker compose up -d --build idrac-admin idrac-worker idrac-scheduler
```

## Local Development

Start local dependencies from the deployment directory:

```bash
cd deploy
docker compose up -d mysql redis victoria-metrics
```

Run the backend:

```bash
cd ../idrac-admin
go mod download
go run ./cmd/server -c configs/config.yaml
```

Run the frontend:

```bash
cd ../idrac-web
npm ci
npm run dev
```

The Vite development server proxies API requests according to `idrac-web/vite.config.ts`.

## Validation

Before publishing or upgrading, run:

```bash
cd idrac-admin
go test ./...
```

```bash
cd idrac-web
npm run build
```

## Backup

Back up these items regularly:

- `deploy/.env`
- MySQL data volume
- Redis data volume
- VictoriaMetrics data volume, if `TSDB_DRIVER=victoria`

Example MySQL backup:

```bash
docker exec idrac-mysql mysqldump -uroot -p idrac > idrac_backup.sql
```

You will be prompted for the MySQL root password configured in `.env`.

## Upgrade

Pull the latest code, rebuild images, and restart services:

```bash
git pull
cd deploy
docker compose up -d --build
```

Check logs after every upgrade:

```bash
docker compose logs -f idrac-admin idrac-worker idrac-scheduler
```

## Troubleshooting

- Backend cannot connect to MySQL: verify `MYSQL_*` values in `.env`, then check `docker compose logs mysql`.
- Backend cannot connect to Redis: verify `REDIS_PASSWORD` and check `docker compose logs redis`.
- No monitoring data: confirm BMC/iDRAC network reachability, credentials, protocol settings, and `COLLECT_INTERVAL`.
- Login password mismatch: verify `ADMIN_INIT_PASSWORD` before the first initialization. If the admin user already exists, change the password from the application or database according to your operational policy.
- VictoriaMetrics has no data: verify `TSDB_DRIVER=victoria`, `VICTORIA_BASE_URL`, and `docker compose logs victoria-metrics`.
