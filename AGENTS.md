# 后端接口迁移平台（migration）

本文件是面向所有编码代理（CodeBuddy、Claude Code 等）与开发者的**权威架构说明**，`CLAUDE.md` 与 `CODEBUDDY.md` 均为指向本文件的软链接。**以实际代码为准**：旧的 `README.md`、`docs/design/*` 与历史文档存在大量与代码不符的描述，冲突时以本文件与源码为准。

## 关键事实（与旧文档相反，务必注意）

- Java SDK **不直连 Nacos**：它通过 Admin 的内部 HTTP 接口拉取迁移状态与灰度规则；只有 Admin 与 Diff 服务直连配置中心。
- `migration-sdk/migration-sdk-go/` 为空目录且被 `.gitignore` 忽略，**全仓没有任何 `*_test.go`**；Go 侧只有 `migration-demo-go` 示例。
- `migration-admin` **没有任何测试源码**（POM 仅声明了测试依赖）。
- 实际 Spring Boot 版本为 **3.1.5**（`pom.xml:26`），README 中的 3.2.0 已过时。

## 项目简介

将一次接口调用包装成「旧方法 + 新方法」的迁移单元，用 7 个渐进状态把流量从旧接口切到新接口；在安全阶段并发调用新旧接口并异步上报响应给独立的 Diff 服务比对；由 Vue 管理后台操作任务、灰度与 Diff 规则，配置经 Nacos 秒级下发。全系统只有 `diff_record` 一张 MySQL 表落库。

## 构建与常用命令（仓库根目录，除非另注）

```bash
mvn clean package -DskipTests                    # 全量打包（部署前置步骤）
mvn clean compile                                # 编译
mvn test                                         # 全部 Java 测试
mvn test -Dtest=DiffDomainServiceTest            # 单个测试类
mvn test -Dtest=DiffDomainServiceTest#methodName # 单个测试方法
mvn -pl migration-diff-service -am test          # 单模块 + 其依赖（admin 模块无测试）
```

- 前端 UI（`migration-admin/migration-admin-ui/`）：`npm install`、`npm run dev`、`npm run build`、`npm run preview`。仅这 3 个脚本，**无 lint / test 脚本**。
- Go 示例：`cd migration-sdk/migration-demo-go && go run .`（无 Go 测试可跑）。
- **仓库未配置任何 lint / format 工具**（无 ESLint、Prettier、checkstyle、spotless、golangci 配置），不要浪费时间寻找。

## 模块结构（根 `pom.xml:15-20` 聚合 4 个 Maven 模块）

- `migration-sdk`（pom）：子模块 `migration-sdk-core`（纯 Java 核心 SDK）、`migration-spring-boot-starter`（自动装配 + AOP）、`migration-demo`（接入示例）；另有非 Maven 目录 `migration-demo-go`（Go 示例）与空的 `migration-sdk-go`。
- `migration-admin`（pom）：唯一 Maven 子模块 `migration-admin-api`（后端 API）；`migration-admin-ui` 是独立的 Vue3 + Vite + TS 工程，**不是 Maven 模块**。
- `migration-diff-service`：独立的 Diff 比对微服务（jar）。
- `migration-config-common`：共享的配置中心网关、DAO、DO 与枚举，被 Admin / Diff / config-common 自身复用。

技术栈：Java 17、Spring Boot 3.1.5、MyBatis-Plus 3.5.7、Nacos Client 2.2.0、Lombok 1.18.30、Disruptor 3.4.4、jjwt 0.11.5、Knife4j；前端 Vue3 + Element Plus + Pinia + Router；编排用 Docker Compose。

## 高层架构与数据流

1. **接入**：业务方用 `MigrationClient.wrap(old, new, paramHandler, postProcessor)` 包装调用，或在方法上标 `@Migration` 由 starter 的 AOP 切面拦截。
   - `@Migration` 属性精确拼写：`key`、`oldMethod`、`newMethod`、`fallBackMethod`（**大写 B**）、`paramHandler`、`postProcessor`，以及线程池参数 `corePoolSize/maxPoolSize/queueCapacity/threadNamePrefix`。
   - `@EnableMigration` 通过 `@Import(MigrationAutoConfiguration.class)` 生效；**没有 spring.factories / AutoConfiguration.imports，必须显式加此注解**。方法描述符支持 `methodName`、`beanName#methodName`、`beanName.methodName`。
2. **配置读取（SDK）**：`ConfigClient` SPI 的默认实现 `HttpConfigClient` 调用 **Admin 内部接口** `POST /api/internal/sdk/migration_task/query`（body `{"migration_key":...}`）与 `GET /api/internal/sdk/gray_rule/list?migration_key=...`，请求头 `X-Internal-Token`，默认地址 `http://localhost:8080`。`CachedConfigClient` 用内存 map 缓存并定时刷新（默认 60s）。拉取失败降级为 OLD 状态 + 空灰度规则。
3. **决策（SDK core）**：按状态从 `MigrationStrategyRegistry` 取策略（见下表），灰度匹配 `DefaultGrayMatcher` 支持 `PERCENTAGE/BLACKLIST/WHITELIST/EXPRESSION`（EXPRESSION 用 JMESPath，主体依次取 `userId/user_id/uid/id`）。
4. **Diff 上报（SDK）**：需要比对时，`AbstractMigrationStrategy.sendDiffAsync` 序列化 `DiffRequest`（全 snake_case），投入 `DisruptorDiffServiceCaller` 的 Disruptor 环形队列（容量 1024*1024，worker 默认 4）；队列满则丢弃计数。消费线程 `POST {diffServiceUrl}/api/v1/diff`，带 `X-Internal-Token`，默认地址 `http://localhost:8081`。
5. **比对与落库（Diff 服务）**：`DiffApplicationService` 经 `DefaultDiffRuleRepository → DiffRuleConfigDAO` 从配置中心读规则，`DiffDomainService` 用 zjsonpatch 生成差异并应用规则，结果写入 **唯一的表 `diff_record`**（MySQL），可选告警。
6. **管理端（Admin）**：UI 通过 Admin API 读写任务/灰度/Diff 规则并发布到配置中心；Diff 记录检索与统计从 `diff_record` 读取。

### 7 个迁移状态（`migration-sdk-core` 的 `MigrationTaskStatus`，code 1-7）

| code | 状态 | 行为 | 返回来源 | Diff |
|---|---|---|---|---|
| 1 | OLD | 仅调旧 | 旧 | 否 |
| 2 | VALIDATION_GRAY | 命中灰度：旧为主、新异步；未命中：仅旧 | 旧 | 命中时 |
| 3 | VALIDATION_ALL | 旧为主、新异步 | 旧 | 是 |
| 4 | GO_LIVE_GRAY | 命中：仅新；未命中：旧为主 + 异步新 | 命中新/否则旧 | 未命中时 |
| 5 | GO_LIVE_ALL | 新为主、旧异步 | 新 | 是 |
| 6 | DECOMMISSIONING_GRAY | 命中：仅新；未命中：新为主 + 异步旧 | 新 | 未命中时 |
| 7 | DECOMMISSIONING_ALL | 仅调新 | 新 | 否 |

策略类均在 `migration-sdk-core/.../core/strategy/`：`OldOnlyStrategy`、`ValidationGrayStrategy`、`ValidationAllStrategy`、`GoLiveGrayStrategy`、`GoLiveAllStrategy`、`DecommissioningGrayStrategy`、`DecommissioningAllStrategy`。注意 `migration-config-common` 有同名枚举副本（多了 `canSwitchTo`），core **不使用它**。

## 配置中心（Nacos 或进程内 MEMORY）

- 网关抽象 `ConfigCenterGateway`（`DEFAULT_GROUP = "DEFAULT_GROUP"`，`publish/getConfig/delete`）；实现 `NacosConfigCenterGateway` / `MemoryConfigCenterGateway`，由各服务 `ConfigCenterConfig` 按 `type`（仅 `MEMORY`/`NACOS` 有效）选择。
- Admin 发布时由 config-common 的 DAO 拼装 dataId（均用 `DEFAULT_GROUP`）：
  - `MigrationTaskConfigDAO`：`migration_task_{key}` + 索引 `migration_task_index`。
  - `GrayRuleConfigDAO`：`gray_rule_{key}`。
  - `DiffRuleConfigDAO`：`diff_rule_{key}`。
- Diff 服务读规则：`getConfig("diff_rule_" + migrationKey, "DEFAULT_GROUP")`，**单一前缀、单一 group、无多级回退**；异常/空内容降级为空规则列表。旧测试 `ConfigCenterDiffRuleRepositoryTest` 整文件被注释，其中的 `migration_`/`DIFF_RULE_GROUP`/`diff_` 与多级 fallback 均为陈旧描述，切勿采信。
- 规则 JSON 字段为 snake_case（如 `migration_key`、`rule_type`、`field_path`、`rule_value`）。

## Diff 规则执行（Diff 服务 `domain/rule` 与 `domain/service`）

- 类型 `DiffRuleType`：`IGNORE`（忽略，不上报）、`TOLERANCE`（数值容差，仅 MODIFY）、`SCRIPT`（SpEL，变量 `#oldValue/#newValue/#fieldPath/#diffType`，表达式即 `ruleValue`，异常保守上报）、`SORT`（无独立执行器，在 `DiffDomainService.applySortRules` 中对待比对数组排序）。
- 路径匹配：先去掉 `$.`/`$` 前缀；`*` 全匹配，`.*` 前缀匹配，`[*]` 转数字下标正则；**没有通用 glob**。
- 规则按 `weight` 降序应用；差异类型 `DiffType` = `ADD/REMOVE/MODIFY`。

## DDD 分层与接口

Admin API 与 Diff 服务均按 `interfaces`（Controller/Assembler/DTO）→ `application`（Service/Command）→ `domain`（Model/Repository 接口/Service/规则）→ `infrastructure`（配置、Repository 实现、DAO）分层；`interfaces` 不得直接访问 Mapper/DAO。

- Admin 接口（前缀 `/api/v1`，动作式路径，非 RESTful）：
  - `migration_task`：`create/update/query/delete/update_status`（POST）、`list/list_all`（GET）。
  - `gray_rule`、`diff_rule`：`create/update/delete/update_enable`（POST）、`list`（GET）。
  - `diff_record`：`list/detail/statistics`（GET）。
  - `auth`：`login/logout`（POST）、`query_current_user`（GET）。
  - `alert-rules`、`alert-templates`：告警规则/模板 CRUD 与列表（POST/GET）。
  - `@Hidden` 内部接口 `/api/internal/sdk`：`POST migration_task/query`、`GET gray_rule/list`（SDK 调用，走 `X-Internal-Token`）。
- Diff 接口：`POST /api/v1/diff`、`POST /api/v1/diff/batch`（SDK 上报，走 `X-Internal-Token`）。
- 统一响应 `Result(code/message/data)`；分页用 `PageResult`；JSON 字段一律 snake_case。

## 鉴权与安全（当前**确实拦截**）

- Admin `JwtSecurityInterceptor` 拦截 `/api/v1/**`（排除 `auth/login`、`/api/internal/sdk/**`、Knife4j 文档路径）：无有效 `Bearer` JWT 时返回 **HTTP 200** + `Result.fail(UNAUTHORIZED)` JSON（不是 401）。`JwtTokenProvider` 用 HS256，密钥来自 `migration-admin.auth.jwt-secret`。
- Admin `InternalTokenInterceptor` 保护 `/api/internal/sdk/**`，校验请求头 `X-Internal-Token`。
- Diff `InternalTokenInterceptor` 保护 `/api/v1/diff` 与 `/api/v1/diff/**`，同样返回 HTTP 200 + 失败 JSON。
- 启动时校验：`AuthProperties` 要求账号/密码/jwtSecret/internalToken 非空且 jwtSecret ≥ 32 字节。
- 注意：local `application.yml` 的环境变量前缀是 `MIGRATION_AUTH_*`，prod 是 `MIGRATION_ADMIN_AUTH_*`；local 的 `internal-token` 为硬编码字面量 `MIGRATION_DEFAULT_SDK_TOKEN`。Diff 侧前缀为 `migration-diff.auth.*` / `MIGRATION_DIFF_*`。

## 持久化与部署

- 唯一 SQL 表 `diff_record`（schema：`docs/migration/schema.sql`，3 个索引）；config-common 中其它 `*ConfigDAO` 虽带 `@Mapper`，实为配置中心包装类，**不是 SQL 表**。
- Profile：默认 `local`，`application-local.yml` 不存在；prod 用 `SPRING_DATASOURCE_*` 等环境变量注入。
- 部署（`deploy/`）：先根目录 `mvn clean package -DskipTests`，再 `docker-compose up -d --build`（`deploy/README.md`）。`deploy/deploy.sh` 实际只做 `docker-compose down/pull/up -d`（**不含 mvn，也不带 --build**）。复制 `.env.example` 为 `.env`。
- 容器映射（以 `deploy/docker-compose.yml` 为准）：UI 宿主 `8088:80`、Admin API `8090:8080`、Diff `8091:8081`。故文档地址为 UI `http://localhost:8088`、Admin `http://localhost:8090/doc.html`、Diff `http://localhost:8091/doc.html`；`deploy.sh` 末尾回显的 8080/8081/localhost:80 已过时。
- `.env` 关键变量：`MIGRATION_ADMIN_CONFIG_CENTER_*`、`MIGRATION_DIFF_CONFIG_CENTER_*`、`MIGRATION_ADMIN_AUTH_*`、`MIGRATION_DIFF_AUTH_INTERNAL_TOKEN`、`SPRING_DATASOURCE_*`、`HOST_IP`、`SPRING_PROFILES_ACTIVE`（示例为 `local`）。

## 代码约定

JSON 字段 snake_case；Java 枚举 `UPPER_SNAKE_CASE`（Go 若实现用 `PascalCase`）；目录/artifact 用 kebab-case，服务注册名用点分隔（`migration.admin.api`、`migration.diff.service`）；Java 遵循 Google Java Style（4 空格、行长 120、UTF-8、广泛用 Lombok）；API 用动作式路径而非 RESTful，写操作优先 POST，统一响应 `Result(code/message/data)`、分页 `PageResult`。
