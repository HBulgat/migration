# Migration MCP Server（内置于 `migration-server`）

`migration-server` 原生内置了远程 **Streamable HTTP MCP Server**（端点 `POST /mcp`，`serverInfo.name` 为 `bulgat.migration.admin`，在 `--mode=all` 或 `--mode=admin` 下自动启用），直接访问进程内 `ConfigStore`、`RecordStore` 与 `DiffEngine`，**无需本地安装任何二进制或额外进程**。

## 1. 客户端接入配置

支持两种认证方式（任选其一，未通过返回标准 HTTP `401`）：
- `X-Internal-Token`：静态服务令牌（与 `MIGRATION_AUTH_INTERNAL_TOKEN` 一致，适合长期免过期接入）
- `Authorization: Bearer <jwt>`：通过 Challenge-Response 登录签发的管理员 JWT（与管理端共享登出撤销黑名单，登出后立即失效）

在支持远程 Streamable HTTP MCP 的客户端（Antigravity、Cursor、Claude Code 等）中配置：

```json
{
  "mcpServers": {
    "migration": {
      "url": "https://<your-migration-host>/mcp",
      "headers": {
        "X-Internal-Token": "<your-internal-token>"
      }
    }
  }
}
```

## 2. 暴露的 MCP Tools（27 个）

- **迁移任务**：`migration_task_list`、`migration_task_get`、`migration_task_create`、`migration_task_update`、`migration_task_update_status`、`migration_task_delete`
- **灰度规则**：`migration_gray_rule_list`、`migration_gray_rule_create`、`migration_gray_rule_update`、`migration_gray_rule_enable`、`migration_gray_rule_delete`
- **Diff 规则**：`migration_diff_rule_list`、`migration_diff_rule_create`、`migration_diff_rule_update`、`migration_diff_rule_enable`、`migration_diff_rule_delete`
- **Diff 记录与统计**：`migration_diff_record_list`、`migration_diff_record_detail`、`migration_diff_statistics`
- **告警规则**：`migration_alert_rule_list`、`migration_alert_rule_create`、`migration_alert_rule_update`、`migration_alert_rule_enable`、`migration_alert_rule_delete`
- **告警模板**：`migration_alert_template_list`、`migration_alert_template_create`、`migration_alert_template_update`

## 3. 暴露的 MCP Resources（2 个）

- `migration://tasks` — 全量迁移任务及当前阶段（1–7）
- `migration://statistics` — 全局 Diff 比对统计（总数、差异数、差异率、新旧平均耗时）
