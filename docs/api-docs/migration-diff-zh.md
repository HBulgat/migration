# Diff 与 SDK 接入 API 文档（`bulgat.migration.diff` · Go v2）

- **服务规范名**：`bulgat.migration.diff`（`migration-server --mode=diff`；合体部署 `--mode=all` 时由 `bulgat.migration.admin` 同端口提供）
- **鉴权方式**：所有接口强制校验请求头 `X-Internal-Token: <MIGRATION_AUTH_INTERNAL_TOKEN>`（恒定时间比较），鉴权失败返回 HTTP 200 + `code=401` JSON。

---

## 1. SDK 配置拉取接口（`/api/internal/sdk`）

### 1.1 查询迁移任务状态
- **接口**：`POST /api/internal/sdk/migration_task/query`
- **请求体**：`{"migration_key": "order-detail-query"}`
- **响应**：返回 `MigrationTask`（含 `migration_key`、`status` 1–7、`description`）。

### 1.2 拉取灰度规则列表
- **接口**：`GET /api/internal/sdk/gray_rule/list?migration_key=order-detail-query`
- **响应**：返回 `GrayRule[]`（空结果恒为 `[]`）。

---

## 2. Diff 比对上报接口（`/api/v1/diff`）

### 2.1 单条比对上报
- **接口**：`POST /api/v1/diff`
- **核心字段**：
  ```json
  {
    "migration_key": "order-detail-query",
    "trace_id": "tr-20261229-001",
    "old_json": "{\"id\":1,\"price\":99.5}",
    "new_json": "{\"id\":1,\"price\":99.5}",
    "old_cost_time_ms": 24,
    "new_cost_time_ms": 9,
    "old_success": true,
    "new_success": true,
    "migration_status": 3,
    "gray_hit": true
  }
  ```
- **限制**：`migration_key` 最长 64 字符；`old_json` / `new_json` 单字段最大 2MB；`trace_id` 为空时服务端自动补全 `tr-<uuidv7>`。
- **处理流程**：加载并按 `weight` 降序应用 `SORT` → 递归比对（`UseNumber()` 保持 64 位整数精度）→ 应用 `IGNORE` / `TOLERANCE` / `SCRIPT` (CEL `CostLimit=10000`) 规则 → 记录 Prometheus 指标 → 按 `NoDiffSampleRate` 落库 `diff_record` → 有差异或异常时异步触发飞书告警（带每任务滑动窗口限流）。

### 2.2 批量比对上报
- **接口**：`POST /api/v1/diff/batch`
- **请求体**：`ExecuteRequest[]`（单批最多 `200` 条，服务端工作池并发执行）。
