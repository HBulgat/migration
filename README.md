# Migration 后端接口迁移平台（Go v2）

**Migration** 是一个面向微服务重构与遗留系统升级场景的**渐进式接口迁移与实时响应 Diff 平台**。通过 **7 阶段切流状态机**、**多维灰度策略**、**毫秒级异步并发 Diff（含 CEL 沙箱规则）**、**内置远程 MCP Server** 与 **Prometheus / Grafana 监控闭环**，让核心接口重构切流做到**零感知、可验证、随时回退**。

---

## 核心特性

- **7 阶段渐进式切流**：`OLD (1)` → `VALIDATION_GRAY (2)` → `VALIDATION_ALL (3)` → `GO_LIVE_GRAY (4)` → `GO_LIVE_ALL (5)` → `DECOMMISSIONING_GRAY (6)` → `DECOMMISSIONING_ALL (7)`，随时一键回滚。
- **高性能零侵入双 SDK**：
  - **Go SDK**（`migration-sdk/migration-sdk-go`）：`singleflight` 配置缓存、有界异步 Diff 队列、背压丢弃保护、断网自动降级 Stage 1、TraceID 全链路透传。
  - **Java SDK**（`migration-sdk-core` + `migration-spring-boot-starter`）：Spring Boot 3 自动装配、`@Migration` AOP 注解、Disruptor 异步上报。
- **安全精准的 Diff 引擎**：64 位整型无损精度、数组 `SORT` 预处理、`IGNORE` / `TOLERANCE`（十进制精确容差）/ `SCRIPT`（`google/cel-go` 沙箱，支持 `CostLimit` 防死循环），异常差异实时触发飞书告警（带滑动窗口限流）。
- **现代可视化控制面**：React 18 + Ant Design Pro + Recharts（双轴一致率趋势图）+ Monaco Editor（代码高亮与左右逐行 JSON Diff）。
- **AI Agent 原生支持**：
  - 服务端原生内置远程 **Streamable HTTP MCP Server**（`POST /mcp`，27 个管理 Tools + 2 个只读 Resources，零本地安装）。
  - 提供独立 `migration` CLI（`git config` 风格配置、全量管理命令）与配套 Agent Skill（[docs/skills/migration/SKILL.md](docs/skills/migration/SKILL.md)）。
- **企业级安全与可观测性**：Challenge-Response 非明文登录、登出即时撤销 JWT、HTTP 安全响应头、Bearer 鉴权的 `/metrics` Prometheus 端点与开箱即用的 Grafana 大盘。

---

## 系统架构与目录结构

```text
migration/
├── Dockerfile                    # All-in-One 多阶段镜像（React UI + Go Server，~25MB）
├── migration-server/             # 统一 Go 后端（--mode=all|admin|diff）
│   ├── main.go                   # 入口：服务名映射、安全中间件、SPA 托管与优雅停机
│   ├── admin/                    # bulgat.migration.admin 路由 + handler/ 子包
│   ├── diff/                     # bulgat.migration.diff 引擎、告警分发 + handler/ 子包
│   ├── api/                      # 面向 SDK 的高速配置查询与 Diff 接入网关
│   ├── mcp/                      # 内置远程 Streamable HTTP MCP (/mcp) + handler/ 子包
│   ├── store/                    # MySQL 8 / Memory 存储层 + 进程内 TTL 缓存
│   ├── middleware/               # JWT 黑名单鉴权、X-Internal-Token、/metrics Bearer、安全头
│   └── metrics/                  # Prometheus 指标定义
├── migration-admin-ui/           # React 18 + TypeScript + Ant Design Pro + Monaco Editor
├── migration-sdk/
│   ├── migration-sdk-go/         # Go SDK
│   ├── migration-sdk-core/       # Java 核心 SDK
│   └── migration-spring-boot-starter/ # Spring Boot 3 Starter
├── migration-cli/                # migration 命令行工具（GoReleaser + install.sh）
├── migration-demo/               # 分层复杂业务 Demo（Go :9001 + Java :9002）
├── deploy/                       # Docker Compose、Caddy HTTPS、Grafana 大盘、压测工具
└── docs/                         # 文档、MCP 配置与 Agent Skill
```

---

## 7 个标准迁移阶段

| 阶段 | 状态名 | 流量行为 | 返回来源 | Diff 比对 |
| :---: | --- | --- | :---: | :---: |
| `1` | `OLD` | 仅调旧接口 | 旧 | 否 |
| `2` | `VALIDATION_GRAY` | 命中灰度：旧为主、新异步；未命中：仅旧 | 旧 | 命中时 |
| `3` | `VALIDATION_ALL` | 旧为主、新异步 | 旧 | 是 |
| `4` | `GO_LIVE_GRAY` | 命中灰度：仅调新；未命中：旧为主 + 异步新 | 命中新 / 否则旧 | 未命中时 |
| `5` | `GO_LIVE_ALL` | 新为主、旧异步 | 新 | 是 |
| `6` | `DECOMMISSIONING_GRAY` | 命中灰度：仅调新；未命中：新为主 + 异步旧 | 新 | 未命中时 |
| `7` | `DECOMMISSIONING_ALL` | 仅调新接口 | 新 | 否 |

---

## 快速开始

### 1. 本地启动服务端与前端

```bash
# 启动后端（支持 MySQL 或设置 MIGRATION_USE_MEMORY_STORE=true 免数据库快速体验）
cd migration-server
MIGRATION_USE_MEMORY_STORE=true \
MIGRATION_AUTH_USERNAME=admin \
MIGRATION_AUTH_PASSWORD=change-me \
MIGRATION_AUTH_JWT_SECRET=replace-with-random-secret-at-least-32-bytes \
MIGRATION_AUTH_INTERNAL_TOKEN=replace-with-random-token \
go run .

# 启动 React 管理后台（默认 http://127.0.0.1:3000）
cd migration-admin-ui && pnpm install && pnpm dev
```

### 2. Docker Compose / 云端 PaaS 一键部署

- **本地 / 远程服务器 Docker Compose**（含 Caddy 自动 Let's Encrypt HTTPS 叠加配置）：
  ```bash
  cp deploy/.env.example deploy/.env
  docker compose -f deploy/docker-compose.yml --env-file deploy/.env up -d --build
  # 如需远程自动 HTTPS + DuckDNS：
  docker compose -f deploy/docker-compose.yml -f deploy/docker-compose.https.yml --env-file deploy/.env up -d --build
  ```
- **零服务器一键上线（Render / Railway 等 PaaS）**：直接关联本仓库使用根目录 [Dockerfile](Dockerfile) 构建单容器镜像，配好 `MIGRATION_AUTH_*` 与 `MIGRATION_MYSQL_DSN`（或 `MIGRATION_USE_MEMORY_STORE=true`）即可获得自动 HTTPS 域名。

---

## SDK、CLI、MCP 与监控文档

- **Go / Java SDK 接入指南**：[docs/skills/migration/sdk-integration.md](docs/skills/migration/sdk-integration.md)
- **CLI 使用与 Agent Skill**：[docs/skills/migration/SKILL.md](docs/skills/migration/SKILL.md)
- **内置远程 MCP Server 接入（`POST /mcp`）**：[docs/mcp.md](docs/mcp.md)
- **Prometheus & Grafana Cloud 监控大盘**：
  - 指标端点：`GET /metrics`（需 `Authorization: Bearer <MIGRATION_AUTH_INTERNAL_TOKEN>`）
  - 预置 Grafana Dashboard JSON：[deploy/grafana/migration-dashboard.json](deploy/grafana/migration-dashboard.json)

---

## 压测表现参考

基于 `deploy/loadtest/main.go` 对接入 SDK 的真实业务 Demo 进行全 7 阶段压测（0 错误）：
- **Go Demo（含模拟 DB 耗时）**：Stage 1–3 双跑异步 Diff 保持 **3,220+ QPS**（主链路损耗 < 0.2%），切流至 Stage 5–7 后提升至 **8,280+ QPS**，服务常驻内存约 **28 MB**。
- **Java Demo（内存型接口）**：全 7 阶段稳定 **30,000–58,000 QPS**，背压队列自动保护主链路零超时、零异常。

---

## License

[MIT](LICENSE)
