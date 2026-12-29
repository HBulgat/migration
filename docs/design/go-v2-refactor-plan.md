# Migration 平台 Go v2 轻量化重构架构与实施计划

> 本文档是 `migration` 平台向 Go 轻量化版本演进的设计与实施蓝图，评审通过后再进入编码阶段。

## 1. 背景与重构目标

### 1.1 现状痛点
当前 Java 服务端（`migration-admin-api` + `migration-diff-service` + `migration-config-common`）功能完备，但在轻量化部署与长期维护上存在明显负担：
- **部署偏重**：需要同时运行两个 JVM 进程（Admin + Diff）+ Nacos + MySQL + Nginx，对低配服务器极不友好。
- **外部强耦合**：强依赖 Nacos 存业务配置（通过 `migration_task_index` 维护索引），且依赖私有 Maven 库 `top.bulgat:common-*`。
- **生产能力缺口**：`diff_record` 含 6 个 `LONGTEXT` 字段却无采样与自动清理；告警无聚合/静默防风暴；缺少 Prometheus 指标；`migration-admin-api` 无单元测试；`migration-sdk-go` 为空目录。

### 1.2 重构目标
1. **更轻**：将 `admin-api`、`diff-service`、`config-common` 合并为一个 Go 服务端 **`migration-server`**，单二进制交付，默认使用 **MySQL 存配置 + 进程内缓存**，**Nacos 降级为可选后端**；容器内存目标 < 60MB、镜像 < 30MB。
2. **更好维护**：去掉私有库依赖，采用清晰简洁的分层结构，补全核心单元测试、集成测试与标准可观测性（`/metrics`、`/healthz`、`slog`）。
3. **100% 后端协议兼容**：严格兼容现有 `/api/v1/*` 与 `/api/internal/sdk/*` 协议（`snake_case`、响应结构、鉴权方式），**现有 Java SDK 零改动即可无缝对接**，新旧前端平滑切换。
4. **安全可控的脚本规则**：Diff `SCRIPT` 规则从 Java SpEL 升级为 **`google/cel-go`** 强类型沙箱。
5. **前端升级与 Go 生态补齐**：管理后台从 Vue3 升级为 **React + Ant Design Pro**；同步实现 `migration-sdk/migration-sdk-go`，跑通 `migration-demo-go`。

---

## 2. 总体架构设计

### 2.1 运行模式：单工程、可合可拆
`migration-server` 通过启动参数 `--mode`（或环境变量 `MIGRATION_MODE`）控制暴露的角色：
- `--mode=all`（**默认**）：单进程同时提供 Admin API（含内部 SDK 接口）与 Diff API，适合中小规模与单机部署，配置变更进程内毫秒级生效。
- `--mode=admin` / `--mode=diff`：按角色独立水平扩展，复用同一份镜像与配置，兼容现有 `docker-compose.yml` 双端口拓扑（`8080` / `8081`）。

```mermaid
flowchart LR
    UI["migration-admin-ui (React + Ant Design Pro)"] -->|"/api/v1/* (JWT)"| Admin
    JavaSDK["Java SDK (保留)"] -->|"HTTP (Token)"| API
    GoSDK["Go SDK (新建)"] -->|"HTTP / 可扩展 RPC (Token)"| API

    subgraph Server["migration-server (Go 单二进制, mode=all|admin|diff)"]
        Admin["admin/ 管理后台接口 (Task/Gray/DiffRule/Alert/Record/Auth)"]
        API["api/ SDK 专用高速接入层 (HTTP / 可扩展 gRPC)"]
        Diff["diff/ Diff 引擎与告警 (SORT + JSON Diff + CEL + 飞书)"]
        Cache["配置本地缓存 (TTL + 变更广播)"]
        Store["ConfigStore 接口"]
    end

    Admin --> Store
    API -->|直读内存缓存| Cache
    API -->|异步投递/调用| Diff
    Diff --> Cache
    Cache --> Store
    Diff --> DB[("MySQL")]
    Store -->|默认| DB
    Store -.->|可选插件| Nacos[("Nacos v2")]
```

### 2.2 仓库目录规划（扁平结构，清晰区分 `admin`、`diff` 与 `api`）
```text
migration/
├── migration-server/                  # [新增] Go 统一服务端 (module: github.com/HBulgat/migration-server)
│   ├── main.go                        # 启动入口（--mode=all|admin|diff, --config）
│   ├── go.mod
│   ├── Dockerfile                     # 多阶段构建（distroless/alpine，~20MB）
│   ├── config/                        # 配置加载（YAML + 环境变量覆盖）
│   ├── model/                         # 公共领域模型、7状态枚举、统一 Result 与错误码
│   ├── store/                         # 公共存储层
│   │   ├── configstore/               # ConfigStore 接口：mysql / nacos / memory + 缓存
│   │   └── recordstore/               # diff_record 持久化、分页、聚合统计、TTL 清理
│   ├── middleware/                    # 公共 HTTP 中间件（JWT、InternalToken、日志）
│   ├── metrics/                       # Prometheus 指标注册
│   ├── api/                           # SDK 专用接入层（HTTP / 可扩展 RPC/gRPC，直读本地缓存快速响应配置查询与 Diff 上报）
│   ├── admin/                         # Admin 服务（管理后台路由/Handler/Service：Task、Gray、DiffRule、Alert、Record、Auth）
│   ├── diff/                          # Diff 服务（JSON 比对引擎、CEL 沙箱、批量工作池、飞书告警与限流）
│   └── migrations/                    # SQL Schema（MySQL）
├── migration-admin-ui/                # [重构] React + Ant Design Pro 管理后台（去掉原 migration-admin/ 目录层）
├── migration-sdk/
│   ├── migration-sdk-go/              # [补全] Go SDK (module: github.com/HBulgat/migration-sdk-go)
│   ├── migration-demo-go/             # [保留验证] 现有 Go 示例
│   ├── migration-sdk-core/            # [保留] Java 核心 SDK
│   └── migration-spring-boot-starter/ # [保留] Java Starter
├── deploy/                            # [更新] 部署脚本、docker-compose、Nginx 反向代理配置与 .env 模板
└── docs/                              # [整理] 架构设计、API 文档、接入指南与 SQL Schema
```

---

## 3. 存储与配置模型升级

### 3.1 `ConfigStore` 抽象（默认 DB，可选 Nacos）
定义统一的配置存储接口，所有规则读写只依赖该接口：
- **`mysql` 模式（默认）**：使用 **MySQL 8** 统一存储配置与 `diff_record`，彻底替代 Nacos `migration_task_index` 单 JSON 索引，消除并发写 CAS 冲突。
- **`nacos` 模式（可选）**：基于 `nacos-sdk-go/v2`，保留 `migration_task_{key}`、`gray_rule_{key}`、`diff_rule_{key}` 等完全一致的 dataId 规范，兼容存量 Nacos 数据平滑过渡。
- **`memory` 模式**：进程内并发安全 map，供单测与纯内存演示使用。

**缓存与一致性**：
- 单进程（`mode=all`）：写操作落库后直接失效/更新进程内缓存，Diff 引擎与 SDK 内部接口**毫秒级可见**。
- 多实例拆分（`mode=admin` + `mode=diff`）：`db` 模式下基于本地短 TTL 缓存（默认 10s，可配）+ 轻量版本号轮询；`nacos` 模式下走 `ListenConfig` 推送刷新。

### 3.2 数据库表设计
1. **`diff_record`**：**100% 沿用**现有 [schema.sql](file:///Users/bulgat/Develop/migration/docs/migration/schema.sql) 字段与索引，无缝复用历史数据。
2. **新增 5 张轻量配置表**（仅 `db` 模式自动建表/迁移）：
   - `migration_task`：`migration_key`（PK）、`status`（1-7）、`description`、`create_time`、`update_time`
   - `gray_rule`：`rule_id`（PK）、`migration_key`（IDX）、`rule_type`、`rule_value`、`enable`、`create_time`、`update_time`
   - `diff_rule`：`rule_id`（PK）、`migration_key`（IDX）、`rule_type`、`field_path`、`rule_value`、`enable`、`weight`、`create_time`、`update_time`
   - `alert_rule`：`rule_id`（PK）、`migration_key`（IDX）、`name`、`enable`、`channel`、`template_key`、`receivers_json`、`create_time`、`update_time`
   - `alert_template`：`template_key`（PK）、`name`、`channel`、`template_json`、`create_time`、`update_time`

---

## 4. API 协议完全兼容规范

严格对齐现有 `migration-admin-api` 与 `migration-diff-service` 的路由、HTTP 方法、字段名与响应包装：

### 4.1 统一响应与鉴权兼容
- **统一响应**：`{"code": 200, "message": "success", "data": ...}`（JSON 全字段 `snake_case`，空切片序列化为 `[]` 而非 `null`）。
- **鉴权中间件**：
  - `JWTMiddleware`：保护 `/api/v1/**`（排除 `/api/v1/auth/login`、`/api/v1/diff`、`/api/v1/diff/batch`），校验 `Authorization: Bearer <token>`（HS256，密钥 ≥ 32 字节）；失败返回 **HTTP 200 + `Result.fail(UNAUTHORIZED)`**（与现有前端拦截器保持一致）。
  - `InternalTokenMiddleware`：保护 `/api/internal/sdk/**` 与 `/api/v1/diff*`，校验 `X-Internal-Token`；失败返回 **HTTP 200 + 失败 JSON**。

### 4.2 路由清单（精确对齐现有命名差异）
| 分组 | 路由前缀 | 接口列表（注意下划线与中划线差异） |
|---|---|---|
| 认证 | `/api/v1/auth` | `POST /login`、`POST /logout`、`GET /query_current_user` |
| 迁移任务 | `/api/v1/migration_task` | `POST /create`、`POST /update`、`POST /query`、`POST /delete`、`POST /update_status`、`GET /list`、`GET /list_all` |
| 灰度规则 | `/api/v1/gray_rule` | `POST /create`、`POST /update`、`POST /delete`、`POST /update_enable`、`GET /list` |
| Diff 规则 | `/api/v1/diff_rule` | `POST /create`、`POST /update`、`POST /delete`、`POST /update_enable`、`GET /list` |
| Diff 记录 | `/api/v1/diff_record` | `GET /list`、`GET /detail`、`GET /statistics` |
| 告警规则 | `/api/v1/alert-rules` | `POST /create`、`POST /update`、`POST /update-enable`、`POST /delete`、`POST /list` |
| 告警模板 | `/api/v1/alert-templates` | `POST /create`、`POST /update`、`POST /list` |
| SDK 内部接口（`api/`） | `/api/internal/sdk` | `POST /migration_task/query`、`GET /gray_rule/list`（直读本地缓存，预留 RPC/gRPC 扩展） |
| Diff 上报接口（`api/`） | `/api/v1/diff` | `POST ""`、`POST /batch`（上限 200，可按需扩展 RPC/gRPC 上报） |
| 运维端点（新增） | `/` | `GET /healthz`、`GET /readyz`、`GET /metrics` |

> **Nginx 兼容**：`mode=all` 时只需将 `migration-admin-ui/nginx.conf` 的 `proxy_pass` 指向 Go 服务即可，原有 `/api/internal/` 外网禁止规则保持不变。

---

## 5. 核心引擎详细设计

### 5.1 Diff 比对引擎（`migration-server/diff/`）
1. **精度安全解析**：统一使用 `json.NewDecoder` + `UseNumber()`，将 JSON 数字保留为 `json.Number`，彻底规避 Go `float64` 导致的 64 位 ID（如雪花 ID）精度丢失。
2. **数组排序预处理（`SORT`）**：
   - 支持路径 `data.items`、`data.groups[*].items` 等嵌套数组。
   - 沿用 **Schwartzian transform** 预提取排序 key；数字比较使用 `shopspring/decimal`，字符串按字典序，空值排末尾。
3. **结构化递归 Diff**：
   - 直接递归比对 `map[string]any` / `[]any` / 标量，直接生成 `a.b[0].c` 风格路径与 `ADD` / `REMOVE` / `MODIFY` 差异项，避免 JSON Pointer 二次转换和 move/copy 干扰。
   - 数值相等性判断采用 `decimal` 语义（如 `1.0` 与 `1` 视为相等或按原逻辑严格比对，可通过单测对齐现有 `DiffDomainServiceTest` 行为）。
4. **规则过滤（按 `weight` 降序）**：
   - 路径匹配：支持 `*`、精确匹配、`prefix.*`、`[*]` 数组下标通配，正则编译结果存入线程安全 LRU 缓存（`hashicorp/golang-lru/v2`，消除 Java 侧 `synchronizedMap` 锁竞争）。
   - `IGNORE`：命中即过滤（返回 `shouldReport=false`）。
   - `TOLERANCE`：仅作用于 `MODIFY`，用 `shopspring/decimal` 计算 `|new - old| <= tolerance`。
   - `SCRIPT`（**`google/cel-go`**）：
     - 预置标准 CEL 环境，声明只读变量：`oldValue`（string）、`newValue`（string）、`fieldPath`（string）、`diffType`（string），以及常用安全函数（如 `double()`、`int()`、`size()`、`startsWith()`、`contains()`、`matches()`）。
     - 限制表达式长度（≤ 1024）与执行开销预算（`cel.CostLimit`），防恶意表达式耗尽 CPU。
     - 编译后的 `cel.Program` 存入 LRU 缓存（容量 512）；执行异常时保守返回 `true`（上报差异，不误忽略）。
     - 在规则创建/更新接口增加 **CEL 语法预校验**，配置期即可拦截非法表达式。

**SpEL → CEL 语法迁移参考**：
| 场景 | 原 SpEL | 新 CEL |
|---|---|---|
| 忽略特定差异类型 | `#diffType == 'ADD'` | `diffType != 'ADD'`（返回是否上报） |
| 字符串包含判断 | `#newValue != null && #newValue.contains('test')` | `newValue.contains('test')` |
| 数值差值判断 | `T(Math).abs(Double.parseDouble(#newValue) - Double.parseDouble(#oldValue)) > 0.01` | `double(newValue) - double(oldValue) > 0.01 \|\| double(oldValue) - double(newValue) > 0.01` |

### 5.2 高吞吐与生产稳定性增强（解决原项目痛点）
1. **Diff 采样与记录生命周期**：
   - 支持全局与任务级采样配置（如无差异记录仅按比例落库，有差异/异常记录 100% 落库），大幅降低 `diff_record` 膨胀速度。
   - 内置后台定时清理任务（默认保留 7/30 天，可配），按 `create_time` 分批删除过期记录。
2. **告警防风暴（`migration-server/diff/`）**：
   - 有界 channel（默认 256）+ 异步 worker 发送飞书 Webhook（后续可扩展通用 Webhook / Email）。
   - 增加按 `migration_key` 的**滑动窗口限流/静默**（如同一 key 1 分钟内最多触发 N 次告警，超出后记录抑制计数），防止线上故障引发告警轰炸。
3. **可观测性（`migration-server/metrics/`）**：
   - 暴露 Prometheus `/metrics`：`migration_diff_requests_total`、`migration_diff_duration_seconds`、`migration_diff_has_diff_total`、`migration_alert_sent_total`、`migration_alert_dropped_total`、`migration_config_cache_hits_total`。

### 5.3 Go SDK 设计（`migration-sdk/migration-sdk-go`）
1. **API 兼容现有 `migration-demo-go`**：
   - 提供 `migration.Config`、`migration.NewClient(cfg)`、`client.Wrap(key, paramHandler, postProcessor, oldFn, newFn, fallbackFn)` 与 `migration.Function`、`migration.PostProcessor`，确保 [router.go](file:///Users/bulgat/Develop/migration/migration-sdk/migration-demo-go/router.go) 零改动即可编译运行。
   - 额外提供 Go 泛型封装 `migration.WrapTyped[Req, Resp](...)`，避免新接入方手写 `interface{}` 类型断言。
2. **核心机制**：
   - **7 状态策略**：与 Java `migration-sdk-core` 行为 100% 一致；主路径在调用 goroutine 同步执行，旁路用受控 goroutine 异步执行；「新为主 + 旧异步」失败且走默认降级时，复用后台旧调用 channel 结果（支持可配置的等待超时，不再硬编码 5s）。
   - **配置缓存**：`singleflight` 防止冷启动并发击穿 + 5s 失败退避 + 后台 ticker 刷新（默认 60s，可配），拉取失败降级 `OLD`。
   - **灰度匹配**：支持 `BLACKLIST` / `WHITELIST` / `PERCENTAGE` / `EXPRESSION`（`jmespath/go-jmespath`），主体提取顺序 `userId` → `user_id` → `uid` → `id`。
   - **非阻塞 Diff 上报**：有界 `chan DiffRequest`（默认 16384）+ 4 个 worker goroutine 批量/单条 HTTP POST；队列满立即丢弃并原子计数 + 采样日志；提供 `Close(ctx)` 优雅排空。

---

## 6. 技术选型总览

| 能力 | 推荐依赖 | 理由 |
|---|---|---|
| Web 框架 | `github.com/gin-gonic/gin` | 生态成熟，与现有 `migration-demo-go` 一致 |
| ORM / DB | `gorm.io/gorm` + `gorm.io/driver/mysql` | 统一对接 MySQL，代码简洁、支持连接池与自动迁移 |
| 脚本沙箱 | `github.com/google/cel-go` | 强类型、天然沙箱、支持 CostLimit |
| 高精度数值 | `github.com/shopspring/decimal` | 解决 `TOLERANCE` 与 `SORT` 浮点精度问题 |
| 灰度表达式 | `github.com/jmespath/go-jmespath` | 与 Java SDK 语法一致，`migration-demo-go` 已引入 |
| 缓存 | `github.com/hashicorp/golang-lru/v2` | 线程安全泛型 LRU，替代 Java `synchronizedMap` |
| 认证 | `github.com/golang-jwt/jwt/v5` | 标准 HS256 JWT |
| 配置中心（可选） | `github.com/nacos-group/nacos-sdk-go/v2` | 可选插件，支持 CAS 与监听 |
| 监控与日志 | `prometheus/client_golang` + 标准库 `log/slog` | 轻量、零额外基础设施依赖 |
| 管理后台前端 | React 18 + TypeScript + Ant Design Pro（`@ant-design/pro-components`） | 替代原 Vue3，开箱即用的 `ProLayout` / `ProTable` / `ModalForm` / 图表，大幅减少管理端样板代码 |

---

## 7. 分阶段实施计划与验收标准

### Phase 1：基础骨架与存储层（预计 2-3 天）
- 初始化 `migration-server` Go module、配置加载（YAML + Env）、`slog`、错误码与统一 `Result` 响应体。
- 实现 `ConfigStore`（MySQL / Memory + 缓存）与 `RecordStore`（MySQL `diff_record` CRUD + 统计 + TTL 清理）。
- **验收**：`go test ./...` 通过；MySQL 自动建表与集成测试通过。

### Phase 2：Diff 引擎与告警模块（预计 3-4 天）
- 实现 `UseNumber()` 解析、`SORT`、递归 JSON Diff、`IGNORE` / `TOLERANCE` / `CEL` 规则执行器。
- 将原 Java `DiffDomainServiceTest` 与规则执行器用例完整移植为 Go 表驱动单元测试。
- 实现 `POST /api/v1/diff`、`/batch`、飞书告警与滑动窗口限流、Prometheus `/metrics`。
- **验收**：所有移植用例 100% 通过；可用现有 Java SDK 直接上报到 Go Diff 服务并落库。

### Phase 3：Admin API 与 SDK 接入层（`api/`）实现（预计 3-4 天）
- 实现 JWT / InternalToken 中间件（兼容 HTTP 200 + 业务码语义）。
- 实现 `admin/` 7 组管理端路由（Task / GrayRule / DiffRule / DiffRecord / AlertRule / AlertTemplate / Auth）。
- 实现 `api/` 独立 SDK 接入层（HTTP 版配置查询与 Diff 上报，直读本地内存缓存保证低延迟，预留 RPC/gRPC 协议适配接口）。
- **验收**：全接口集成测试通过；Java SDK 与 curl 验证 `api/` 响应耗时与兼容性。

### Phase 4：补全 `migration-sdk-go` 与可选 Nacos 插件（预计 2-3 天）
- 实现 `migration-sdk/migration-sdk-go`（7 状态策略、灰度、缓存、非阻塞上报、泛型 API）。
- 实现 `ConfigStore` 的 Nacos v2 可选后端。
- **验收**：`migration-demo-go` 直接编译运行并完成 7 状态全链路验证；SDK 单测与并发竞态测试（`go test -race ./...`）全通过。

### Phase 5：管理后台重构（React + Ant Design Pro）（预计 3-4 天）
- 在根目录初始化 `migration-admin-ui/`（React 18 + TypeScript + Ant Design Pro），移除原 `migration-admin/` 目录层。
- 迁移并升级全部业务页面：登录页（JWT）、概览/接入说明、迁移任务管理（含 7 状态流转）、灰度规则管理、Diff 规则管理（含 CEL 表达式校验提示）、Diff 记录列表与详情抽屉（JSON 差异高亮对比）、Diff 统计大盘、告警规则与告警模板管理。
- **验收**：`npm run build` 无错通过；全页面对接 `migration-server` 端到端联调通过。

### Phase 6：部署脚本、文档整理与渐进切换（预计 1-2 天）
- 在 `deploy/` 下更新 `docker-compose.yml`、Nginx 配置与一键构建/部署脚本（支持 MySQL 单机启动与 MySQL+Nacos 生产启动），编写 `migration-server/Dockerfile` 与 `migration-admin-ui/Dockerfile`。
- 在 `docs/` 下整理最新架构文档、API 契约与部署手册，并同步更新 `AGENTS.md`。
- 性能压测对比（内存占用、Diff P99 延迟、QPS），验证与旧 Java 服务端并行部署及一键回滚。
- **验收**：`deploy/` 一键脚本可完整拉起 `migration-server` + `migration-admin-ui`，单机总内存占用符合预期。

---

## 8. 风险与应对

| 风险 | 应对措施 |
|---|---|
| 原 SpEL 脚本规则与 CEL 语法不兼容 | 在接口层增加 CEL 语法校验与明确报错提示；文档提供常用 SpEL → CEL 转换示例；新环境直接写 CEL |
| Go JSON 序列化细节差异（`null` vs `[]`、时间格式、大整数） | 统一初始化空切片、自定义 `YYYY-MM-DD HH:mm:ss` 时间类型、`UseNumber()` 解析，并用联调回归用例锁定 DTO |
| 多实例部署下 DB 配置缓存短暂延迟 | 默认 10s 短 TTL（比原 SDK 60s 轮询更快），对实时性要求极高的多实例场景可切 `--config-store=nacos` |
