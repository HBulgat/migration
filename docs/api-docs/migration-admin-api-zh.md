# 管理端 API 接口文档（`bulgat.migration.admin` · Go v2）

- **服务规范名**：`bulgat.migration.admin`（`migration-server --mode=admin|all`）
- **通用响应格式**：`{"code": 200, "message": "success", "data": ...}`（JSON 字段统一 `snake_case`，空列表序列化为 `[]`）
- **鉴权方式**：除登录挑战与登录接口外，全部 `/api/v1/**` 需携带 `Authorization: Bearer <JWT>`，详见 [migration-auth-api.md](migration-auth-api.md)。

---

## 1. 迁移任务管理（`/api/v1/migration_task`）

| 方法 | 路径 | 说明 | 核心参数 |
|---|---|---|---|
| `POST` | `/api/v1/migration_task/create` | 创建任务 | `migration_key`, `status` (1-7, 默认1), `description` |
| `POST` | `/api/v1/migration_task/update` | 更新任务描述/阶段 | `migration_key`, `status` (可选), `description` |
| `POST` | `/api/v1/migration_task/update_status` | 切换迁移阶段（1-7） | `migration_key`, `status` (1-7) |
| `POST` | `/api/v1/migration_task/query` | 查询单个任务 | `migration_key` |
| `POST` | `/api/v1/migration_task/delete` | 删除任务 | `migration_key` |
| `GET` | `/api/v1/migration_task/list_all` | 查询全部任务（不分页） | 无 |
| `GET` | `/api/v1/migration_task/list` | 分页查询任务 | Query: `migration_key`, `page`, `page_size` (最大200) |

---

## 2. 灰度规则管理（`/api/v1/gray_rule`）

支持规则类型：`PERCENTAGE`（0-100）、`WHITELIST`（JSON 字符串数组）、`BLACKLIST`（JSON 字符串数组）、`EXPRESSION`（JMESPath 表达式）。

| 方法 | 路径 | 说明 | 核心参数 |
|---|---|---|---|
| `POST` | `/api/v1/gray_rule/create` | 创建灰度规则 | `migration_key`, `rule_type`, `rule_value`, `enable`, `rule_id`(可选) |
| `POST` | `/api/v1/gray_rule/update` | 更新灰度规则 | `migration_key`, `rule_id`, `rule_type`, `rule_value`, `enable` |
| `POST` | `/api/v1/gray_rule/update_enable` | 启停灰度规则 | `migration_key`, `rule_id`, `enable` |
| `POST` | `/api/v1/gray_rule/delete` | 删除灰度规则 | `migration_key`, `rule_id` |
| `GET` | `/api/v1/gray_rule/list` | 列出任务灰度规则 | Query: `migration_key` |

---

## 3. Diff 规则管理（`/api/v1/diff_rule`）

支持规则类型：`IGNORE`（忽略字段）、`TOLERANCE`（十进制绝对误差容差）、`SORT`（数组按字段排序预处理）、`SCRIPT`（`google/cel-go` 布尔表达式，可用变量：`oldValue`、`newValue`、`fieldPath`、`diffType`，返回 `true` 时忽略该差异；创建与更新时服务端强制编译校验）。

| 方法 | 路径 | 说明 | 核心参数 |
|---|---|---|---|
| `POST` | `/api/v1/diff_rule/create` | 创建 Diff 规则 | `migration_key`, `rule_type`, `field_path`, `rule_value`, `weight`, `enable` |
| `POST` | `/api/v1/diff_rule/update` | 更新 Diff 规则 | `migration_key`, `rule_id`, `rule_type`, `field_path`, `rule_value`, `weight`, `enable` |
| `POST` | `/api/v1/diff_rule/update_enable` | 启停 Diff 规则 | `migration_key`, `rule_id`, `enable` |
| `POST` | `/api/v1/diff_rule/delete` | 删除 Diff 规则 | `migration_key`, `rule_id` |
| `GET` | `/api/v1/diff_rule/list` | 列出任务 Diff 规则 | Query: `migration_key` |

---

## 4. Diff 记录与统计（`/api/v1/diff_record`）

| 方法 | 路径 | 说明 | 核心参数 |
|---|---|---|---|
| `GET` | `/api/v1/diff_record/list` | 分页检索比对记录 | Query: `migration_key`, `trace_id`, `has_diff` (`true`/`false`), `page`, `page_size` |
| `GET` | `/api/v1/diff_record/detail` | 查看单条完整新旧响应与差异明细 | Query: `id` |
| `GET` | `/api/v1/diff_record/statistics` | 聚合统计（总量、差异数、差异率、新旧平均耗时） | Query: `migration_key`, `start_time` (RFC3339), `end_time` (RFC3339) |

---

## 5. 告警规则与模板（`/api/v1/alert-rules` & `/api/v1/alert-templates`）

| 方法 | 路径 | 说明 | 核心参数 |
|---|---|---|---|
| `POST` | `/api/v1/alert-rules/create` | 创建告警规则 | `migration_key`, `name`, `channel` (`FEISHU`), `template_key`, `receivers` (Webhook 数组), `enable` |
| `POST` | `/api/v1/alert-rules/update` | 更新告警规则 | 同上 + `rule_id` |
| `POST` | `/api/v1/alert-rules/update-enable` | 启停告警规则 | `migration_key`, `rule_id`, `enable` |
| `POST` | `/api/v1/alert-rules/delete` | 删除告警规则 | `migration_key`, `rule_id` |
| `POST` | `/api/v1/alert-rules/list` | 查询任务告警规则 | `migration_key` |
| `POST` | `/api/v1/alert-templates/create` | 创建告警 JSON 模板 | `template_key`, `name`, `channel`, `template` |
| `POST` | `/api/v1/alert-templates/update` | 更新告警 JSON 模板 | `template_key`, `name`, `channel`, `template` |
| `POST` | `/api/v1/alert-templates/list` | 查询全部告警模板 | `{}` |

---

## 6. 运维观测与远程 MCP 端点

- `GET /healthz` / `GET /readyz`：健康检查，返回 `{"status":"ok","service":"bulgat.migration.admin","mode":"..."}`。
- `GET /metrics`：Prometheus 指标端点（需 `Authorization: Bearer <MIGRATION_AUTH_INTERNAL_TOKEN>`）。
- `POST /mcp`：内置远程 Streamable HTTP MCP 端点，详见 [../mcp.md](../mcp.md)。
