# Migration 平台部署指南（Go v2）

本目录包含 **Docker Compose 部署**、**Caddy 自动 HTTPS**、**Grafana 监控大盘**、**Demo 流量回放** 与 **高并发压测工具**。

## 目录说明

| 文件 | 用途 |
|---|---|
| `docker-compose.yml` | 标准部署编排（`migration-server` + `migration-admin-ui`） |
| `docker-compose.https.yml` | 远程服务器 HTTPS 叠加配置（Caddy 自动 Let's Encrypt 证书 + DuckDNS） |
| `Caddyfile` | Caddy 反向代理规则（`/` → UI、`/api/*` 与 `/mcp` → `migration-server`） |
| `.env.example` | 环境变量模板（复制为 `.env` 使用，已纳入 `.gitignore`） |
| `deploy.sh` | 一键构建与启动脚本 |
| `grafana/migration-dashboard.json` | Grafana 预置监控大盘（支持直接导入 Grafana Cloud 或本地 Grafana） |
| `loadtest/main.go` | 纯 Go 高并发压测工具 |
| `demo-traffic.sh` / `demo-traffic-loop.sh` | Go/Java Demo 种子规则初始化与持续流量生成脚本 |

---

## 1. 本地 / 内网 Docker Compose 部署

```bash
cd deploy
cp .env.example .env
# 编辑 .env，设置 MySQL DSN（或 MIGRATION_USE_MEMORY_STORE=true）与强随机密钥
./deploy.sh
```

启动后访问：
- 管理后台 UI：`http://localhost:8088`
- 后端服务：`http://localhost:8080`（`/healthz`、`/mcp`、`/metrics`）

## 2. 远程服务器自动 HTTPS 部署

1. 在 `deploy/.env` 中填好 `MIGRATION_DOMAIN`、`DUCKDNS_SUBDOMAIN`、`DUCKDNS_TOKEN` 及强安全密钥。
2. 放行云服务器 `80` / `443` 端口，执行：
   ```bash
   docker compose -f deploy/docker-compose.yml -f deploy/docker-compose.https.yml --env-file deploy/.env up -d --build
   ```

## 3. 零服务器 PaaS 一键部署（Render 等）

仓库根目录的 [Dockerfile](../Dockerfile) 将 React UI 与 Go `migration-server` 打包为单个 ~25MB 镜像，并自动适配 PaaS 注入的 `PORT` 环境变量：
1. 在 Render 新建 **Web Service（Docker）** 指向本仓库 `master` 分支。
2. 配置环境变量：`MIGRATION_MODE=all`、`MIGRATION_AUTH_USERNAME`、`MIGRATION_AUTH_PASSWORD`、`MIGRATION_AUTH_JWT_SECRET`（>=32 字节）、`MIGRATION_AUTH_INTERNAL_TOKEN`，以及 `MIGRATION_MYSQL_DSN`（或 `MIGRATION_USE_MEMORY_STORE=true`）。

## 4. 接入 Grafana Cloud 监控（零 Agent）

1. 在 Grafana Cloud 中安装 **Metrics Endpoint** 集成并新建 Scrape Job：
   - **URL**：`https://<你的域名>/metrics`
   - **Authentication**：`Bearer`，填入 `MIGRATION_AUTH_INTERNAL_TOKEN`
2. 在 **Dashboards → Import** 上传 `deploy/grafana/migration-dashboard.json` 即可。
