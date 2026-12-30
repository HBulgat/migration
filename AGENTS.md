# 后端接口迁移平台（migration · Go v2）

本文件是面向所有编码代理（Antigravity、Claude Code、CodeBuddy 等）与开发者的**权威架构与开发规范**，`CLAUDE.md` 与 `CODEBUDDY.md` 均为指向本文件的软链接，**一切以本文件与实际源码为准**。

## 核心架构事实

- **服务端已重构为统一 Go 服务**（`migration-server/`），支持 `--mode=all|admin|diff` 合体或拆分布署：
  - Admin 服务规范名：`bulgat.migration.admin`（`mode=admin` / `mode=all`）
  - Diff 服务规范名：`bulgat.migration.diff`（`mode=diff`）
  - 可通过 `MIGRATION_SERVICE_NAME` 覆盖，并自动注入日志、HTTP 头 `X-Service-Name`、`/healthz`、Prometheus `migration_service_info` 与 MCP `serverInfo.name`。
- **不再强依赖 Nacos**：全部配置表（`migration_task`、`gray_rule`、`diff_rule`、`alert_rule`、`alert_template`）与 `diff_record` 统一持久化到 **MySQL 8**（测试/演示支持 `MIGRATION_USE_MEMORY_STORE=true` 进程内内存模式）。
- **SDK 100% 协议兼容**：Go SDK（`migration-sdk/migration-sdk-go`）与 Java SDK（`migration-sdk-core` + `migration-spring-boot-starter`）均通过 `migration-server` 的 `/api/internal/sdk/*` 拉取状态与灰度规则，通过 `/api/v1/diff` 异步上报 Diff，均不直连 MySQL 或 Nacos。
- **前端已迁移为 React 18 + TypeScript + Ant Design Pro + Recharts + Monaco Editor**（根目录 `migration-admin-ui/`），页脚固定 `Powered by bulgat`。
- **内置远程 MCP Server**：直接挂载于 `migration-server` 的 `POST /mcp`（Streamable HTTP JSON-RPC 2.0），共享进程内 Store 与 DiffEngine。
- **CLI 工具**：`migration-cli/`（二进制名 `migration`），覆盖管理端全量接口，支持 `git config` 风格配置与 GoReleaser 发布。

## 仓库目录结构

- `Dockerfile`：根目录 All-in-One 多阶段镜像（打包 React UI + Go `migration-server`，自动适配 `PORT` 与 `MYSQL_*` 环境变量，适用于 Render / Zeabur 等 PaaS 一键部署）。
- `migration-server/`：统一 Go 后端（无 `internal/` / `cmd/`，`main.go` 直接位于根目录）：
  - `admin/`：`router.go` + 平铺按单资源独立文件（`auth_handler.go`、`task_handler.go`、`gray_rule_handler.go`、`diff_rule_handler.go`、`record_handler.go`、`alert_rule_handler.go`、`alert_template_handler.go`、`common.go`）
  - `api/`：`router.go` + `sdk_handler.go`（面向 SDK 的高速配置只读查询网关）
  - `diff/`：`router.go` + `diff_handler.go` + `engine.go`（JSON Diff + CEL 沙箱）+ `service.go`
  - `mcp/`：`router.go` + 平铺工具文件（`mcp_handler.go`、`args.go`、`resources.go`、`task_tools.go`、`gray_rule_tools.go`、`diff_rule_tools.go`、`record_tools.go`、`alert_rule_tools.go`、`alert_template_tools.go`）
  - `service/`（统一应用服务层）、`auth/`（统一 JWT/InternalToken 鉴权）、`alert/`（独立告警分发与可插拔渠道发送器）
  - `config/`、`middleware/`、`metrics/`、`model/`、`store/configstore/`、`store/recordstore/`、`utils/`（ID 生成统一用 `github.com/google/uuid` `uuid.NewV7()`）
- `migration-admin-ui/`：React 18 + Vite + Ant Design Pro + Monaco Editor 前端（包管理器用 `pnpm`）。
- `migration-sdk/`：
  - `migration-sdk-go/`：纯 Go SDK（7 阶段状态机、`singleflight` 缓存、有界异步 Diff 队列、TraceID 透传）
  - `migration-sdk-core/` & `migration-spring-boot-starter/`：Java 17 / Spring Boot 3.1.5 SDK（需显式加 `@EnableMigration`；`@Migration` 降级属性拼写为 `fallBackMethod` 大写 `B`）
- `migration-demo/`：分层业务示例项目（`migration-demo-go/` `:9001` 与 `migration-demo-java/` `:9002`）。
- `migration-cli/`：`migration` 命令行工具（含 `.goreleaser.yaml`、`install.sh`）。
- `deploy/`：Docker Compose、Caddy 自动 HTTPS、Grafana 预置大盘（`deploy/grafana/migration-dashboard.json`）、压测工具（`deploy/loadtest/main.go`）与流量回放脚本。
- `docs/`：文档与 Agent Skill（`docs/skills/migration/SKILL.md`、`docs/skills/migration/sdk-integration.md`、`docs/mcp.md`）。

## 构建与测试命令

```bash
# Go 服务端测试（本地 Go 1.23 环境务必加 GOTOOLCHAIN=local）
cd migration-server && GOTOOLCHAIN=local go test -race ./...

# Go SDK 测试
cd migration-sdk/migration-sdk-go && GOTOOLCHAIN=local go test -race ./...

# CLI 测试与构建
cd migration-cli && GOTOOLCHAIN=local go test -race ./... && GOTOOLCHAIN=local go build -o migration .

# Java SDK 与 Java Demo 编译测试（仓库根目录）
mvn -pl migration-sdk/migration-sdk-core,migration-sdk/migration-spring-boot-starter test
mvn compile -q

# React 前端校验与构建
cd migration-admin-ui && npx tsc -b && npx vitest run && npx vite build
```

## 7 个迁移阶段（1–7）

| code | 状态 | 行为 | 返回来源 | Diff |
|---|---|---|---|---|
| 1 | `OLD` | 仅调旧 | 旧 | 否 |
| 2 | `VALIDATION_GRAY` | 命中灰度：旧为主、新异步；未命中：仅旧 | 旧 | 命中时 |
| 3 | `VALIDATION_ALL` | 旧为主、新异步 | 旧 | 是 |
| 4 | `GO_LIVE_GRAY` | 命中：仅新；未命中：旧为主 + 异步新 | 命中新/否则旧 | 未命中时 |
| 5 | `GO_LIVE_ALL` | 新为主、旧异步 | 新 | 是 |
| 6 | `DECOMMISSIONING_GRAY` | 命中：仅新；未命中：新为主 + 异步旧 | 新 | 未命中时 |
| 7 | `DECOMMISSIONING_ALL` | 仅调新 | 新 | 否 |

## 鉴权与安全机制

- **非明文登录（Challenge-Response）**：登录前先 `GET /api/v1/auth/challenge` 获取 60s 一次性 `nonce`，客户端（前端与 CLI）计算 `SHA-256(SHA-256(username + ":" + password) + ":" + nonce)`，以 `{ username, nonce, password_hash }` 提交 `POST /api/v1/auth/login`；服务端拒绝明文 `password` 并防重放。
- **JWT 鉴权与登出撤销**：`/api/v1/**` 使用 `middleware.JWTWithBlacklist`（HS256，密钥 >= 32 字节），未通过返回 HTTP 200 + `code=401` JSON；`POST /api/v1/auth/logout` 将当前 JWT 写入撤销黑名单（与 `/mcp` 共享），登出后立即失效。
- **SDK 内部鉴权**：`/api/internal/sdk/**` 与 `/api/v1/diff*` 校验 `X-Internal-Token`（优先校验平台签发的动态 `sdk_token` SHA-256 哈希，平滑兼容静态 `MIGRATION_AUTH_INTERNAL_TOKEN`）；线上服务 SDK 凭证严禁访问管理端或 `/mcp`。
- **远程 MCP 鉴权**：`POST /mcp` 与 Admin API、CLI 统一仅校验未撤销的管理员 `Authorization: Bearer <jwt>`，失败返回标准 HTTP `401`。
- **Prometheus 指标鉴权**：`GET /metrics` 强制校验 `Authorization: Bearer <MIGRATION_AUTH_INTERNAL_TOKEN>`，失败返回标准 HTTP `401`（满足 Grafana Cloud Metrics Endpoint 规范）。
- **HTTP 安全头**：全局附加 `X-Content-Type-Options: nosniff`、`X-Frame-Options: DENY`、`Referrer-Policy: no-referrer`。

## 硬性代码规范（必须遵守）

1. **严格 TDD**：新增功能或修复缺陷前先在公开边界写失败测试（Red），再做最小实现（Green）。
2. **禁止未经允许模拟外部服务（死规则）**：测试代码里严禁在未经用户明确允许的情况下模拟（Mock/Fake/Stub）任何外部服务（如飞书 Webhook、MySQL、外部 HTTP API 等）；当测试需要真实外部服务或凭证时，必须先告知用户由用户提供真实环境/凭证，或征得用户同意后再决定测试方式。
3. **禁止出现 `http.go` 大杂烩文件**：所有 HTTP/MCP 模块必须拆分为 `router.go`（只负责路由注册与依赖装配）+ 平铺按单资源/单领域拆分的 `*_handler.go` 或 `*_tools.go`（不保留多余的 `handler/` 子目录）。
4. **单文件行数限制**：Handler / Tool / Router 文件严格控制在 **300 行以内**，超长必须按资源拆分。
5. **注释必须使用中文**：所有 Go 源码注释（包、类型、导出函数、关键逻辑）统一使用简洁清晰的中文。
6. **协议约定**：JSON 字段一律 `snake_case`；`model.Result.Data` 不加 `omitempty`（确保空切片序列化为 `"data":[]` 而非缺失）；API 动作式路径，统一返回 `Result(code/message/data)` 与 `PageData`。
