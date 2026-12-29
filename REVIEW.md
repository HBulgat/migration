# 项目代码 Review 与 Bug 清单

> 审查范围：`migration-sdk`（core / starter / demo / demo-go）、`migration-admin`（api / ui）、`migration-diff-service`、`migration-config-common`、`deploy/`、`pom.xml` 与 `docs/migration/schema.sql`。
>
> 状态说明：`- [ ]` 待修复，`- [x]` 已修复。

---

## 一、P0 紧急（安全漏洞 & 核心功能阻断）

### 1. 安全与凭据风险

- [x] **【Diff 服务 / 严重】`SCRIPT` 规则存在 SpEL 远程代码执行（RCE）漏洞**
  - **位置**：`migration-diff-service/src/main/java/top/bulgat/migration/diff/domain/rule/ScriptDiffRuleExecutor.java:39-51`
  - **修复**：改用基于 `SimpleEvaluationContext.forReadOnlyDataBinding()` 的受限沙箱上下文（仅白名单 `Math`/`Double`/`Integer`/`Long`/`String`/`Boolean`/`BigDecimal` 静态方法，禁止 `getClass`/反射/构造器），限制表达式最大长度 1024，并增加有界 LRU 表达式缓存。

- [x] **【Go Demo / 严重】配置文件中硬编码提交了生产环境 `internal_token` 与线上地址**
  - **位置**：`migration-sdk/migration-demo-go/config/config.json:8-15`
  - **修复**：已移除硬编码线上域名与真实 Token，改为本地默认地址与空 Token，并在 `config/config.go` 中支持环境变量覆盖。（注：已泄露 Token 的线上轮换与 Git 历史清理需由仓库管理员执行）。

- [x] **【Diff 服务单测 / 高危】单元测试硬编码真实飞书 Webhook 并在 `mvn test` 时发真实外网请求**
  - **位置**：`migration-diff-service/src/test/java/top/bulgat/migration/diff/domain/service/AlertServiceTest.java:148-174`
  - **修复**：已替换为 Mock Webhook 与 Mock `NoticeService`，修正 `"t666ext"` 拼写错误，移除 `Thread.sleep(2000)` 并补充断言。（注：原飞书 Webhook 建议在飞书后台轮换）。

- [x] **【Admin / 高危】默认 SDK Token 硬编码、明文密码、时序侧信道与空实现登出**
  - **位置**：
    - `migration-admin/migration-admin-api/src/main/resources/application.yml:12-17`
    - `migration-admin/migration-admin-api/src/main/java/top/bulgat/migration/admin/interfaces/api/AuthController.java:33-36, 58-61`
    - `migration-admin/migration-admin-api/src/main/java/top/bulgat/migration/admin/infrastructure/config/InternalTokenInterceptor.java:27`
    - `migration-diff-service/src/main/java/top/bulgat/migration/diff/infrastructure/config/InternalTokenInterceptor.java:25`
  - **修复**：移除 `application.yml` 硬编码 Token；`AuthController` 支持 BCrypt 哈希校验（兼容明文并打印告警）、常量时间比对与登录失败限流；`JwtTokenProvider` 增加登出 JWT 吊销黑名单；Admin/Diff `InternalTokenInterceptor` 改用 `MessageDigest.isEqual` 常量时间比对并返回 HTTP 401。

### 2. SDK 核心正确性 Bug

- [x] **【SDK Core / 严重】`HttpConfigClient` 误传了 `diffServiceInternalToken`**
  - **位置**：`migration-sdk/migration-sdk-core/src/main/java/top/bulgat/migration/sdk/core/config/HttpConfigClient.java:42-47`
  - **修复**：改为传入 `properties.getConfigCenterInternalToken()`。

- [x] **【SDK Core / 严重】超时默认值导致自动拆箱 NPE 与 5ms 必然超时**
  - **位置**：
    - `migration-sdk/migration-sdk-core/src/main/java/top/bulgat/migration/sdk/core/config/MigrationSdkProperties.java:74, 78`
    - `migration-sdk/migration-sdk-core/src/main/java/top/bulgat/migration/sdk/core/diff/DisruptorDiffServiceCaller.java:50, 182`
    - `migration-sdk/migration-sdk-core/src/main/java/top/bulgat/migration/sdk/core/config/HttpConfigClient.java:45, 199`
  - **修复**：默认值统一改为 `5000` ms，并在 `HttpConfigClient` / `DisruptorDiffServiceCaller` 的 `createHttpClient` 中对 `null` 和非正数做 5000ms 兜底。

- [x] **【SDK Core / 严重】`DefaultGrayMatcher` 多条灰度规则仅评估第一条 + 哈希溢出 + 数字数组匹配失败**
  - **位置**：`migration-sdk/migration-sdk-core/src/main/java/top/bulgat/migration/sdk/core/gray/DefaultGrayMatcher.java:45-71, 96, 112`
  - **修复**：遍历评估所有启用规则（黑名单优先否决，正向规则 OR 匹配）；使用 `Math.floorMod` 避免 `Integer.MIN_VALUE` 哈希溢出；名单统一转 `Set<String>` 兼容数字与字符串数组；缓存改为有界 LRU（上限 512）。

- [x] **【SDK Starter / 严重】`MigrationProperties` 属性绑定错位与重复注册**
  - **位置**：
    - `migration-sdk/migration-spring-boot-starter/src/main/java/top/bulgat/migration/sdk/starter/config/MigrationProperties.java:14-38`
    - `migration-sdk/migration-spring-boot-starter/src/main/java/top/bulgat/migration/sdk/starter/config/MigrationAutoConfiguration.java:26-29`
  - **修复**：统一字段为 `diffServiceCaller`，移除重复 `@Configuration` 与嵌套类 `@ConfigurationProperties`，并在 `MigrationAutoConfiguration` 中使 `configCenterEnable` / `diffServiceEnable` 开关生效。

### 3. Diff 服务核心 Bug

- [x] **【Diff 服务 / 严重】飞书告警模板渲染未做 JSON 转义，多条差异即静默丢失告警**
  - **位置**：`migration-diff-service/src/main/java/top/bulgat/migration/diff/domain/service/AlertService.java:104-126, 148-161`
  - **修复**：改为递归遍历 `JsonNode` 文本节点替换占位符并通过 `treeToValue` 反序列化，彻底避免换行/引号/反斜杠破坏 JSON。

- [x] **【Diff 服务 / 严重】`oldJson`/`newJson` 为 `null` 或空白时直接崩溃，失败调用无法落库和告警**
  - **位置**：`migration-diff-service/src/main/java/top/bulgat/migration/diff/domain/service/DiffDomainService.java:65-67, 80-87`
  - **修复**：`readJson` 对 `null`/空白返回 `NullNode.getInstance()`，保证失败调用正常比对、落库与告警。

### 4. 配置中心并发一致性

- [x] **【Config Common / Admin / 严重】所有 Nacos 配置写入存在 Lost Update 并发覆盖竞态**
  - **位置**：
    - `migration-config-common/src/main/java/top/bulgat/migration/config/common/dal/MigrationTaskConfigDAO.java:77-86`
    - `migration-admin/migration-admin-api/.../DefaultGrayRuleRepository.java:27-43`
    - `migration-admin/migration-admin-api/.../DefaultDiffRuleRepository.java:25-33`
    - `migration-admin/migration-admin-api/.../DefaultAlertRuleRepository.java:25-33`
    - `migration-admin/migration-admin-api/.../DefaultAlertTemplateRepository.java:30-35`
  - **修复**：在 `ConfigCenterGateway` 增加原子 `update(...)`（Nacos 侧基于 `publishConfigCas` + MD5 乐观锁重试，Memory 侧基于 `ConcurrentHashMap.compute`），并改造全部 DAO 与仓储使用原子更新。

- [x] **【Config Common / 高危】`NacosConfigCenterGateway` 忽略发布/删除返回值且 `metaInfo` 未判空**
  - **位置**：`migration-config-common/src/main/java/top/bulgat/migration/config/common/configcenter/NacosConfigCenterGateway.java:20, 46, 75`
  - **修复**：增加 `metaInfo` 判空，校验 `publishConfig` / `removeConfig` 返回值并在返回 `false` 时抛出异常。

---

## 二、P1 高优（性能瓶颈、资源泄漏与契约缺陷）

### 1. 性能与资源稳定性

- [x] **【SDK Core / 严重】`DisruptorDiffServiceCaller` 在 2xx 响应下泄漏 HTTP 连接**
  - **位置**：`migration-sdk/migration-sdk-core/src/main/java/top/bulgat/migration/sdk/core/diff/DisruptorDiffServiceCaller.java:162-176`
  - **修复**：正常 2xx 分支调用 `EntityUtils.consumeQuietly(entity)` 及时归还连接。

- [x] **【SDK Core / 高危】默认关闭配置缓存、连接池仅 2 连接、`computeIfAbsent` 持桶锁做阻塞 I/O**
  - **位置**：
    - `migration-sdk/migration-spring-boot-starter/src/main/java/top/bulgat/migration/sdk/starter/config/MigrationProperties.java:25`
    - `migration-sdk/migration-sdk-core/src/main/java/top/bulgat/migration/sdk/core/config/HttpConfigClient.java:199-208`
    - `migration-sdk/migration-sdk-core/src/main/java/top/bulgat/migration/sdk/core/config/CachedConfigClient.java:46-57`
  - **修复**：默认开启 `cacheEnable=true`；`HttpConfigClient` 配置 `PoolingHttpClientConnectionManager`（100/50）；`CachedConfigClient` 改为无锁快路径 + 按 key 细粒度锁 + 5s 失败退避。

- [x] **【SDK Core / 高危】Disruptor RingBuffer 过大（104 万槽）、非守护线程与无超时关闭**
  - **位置**：`migration-sdk/migration-sdk-core/src/main/java/top/bulgat/migration/sdk/core/diff/DisruptorDiffServiceCaller.java:36, 62-78, 130-141`
  - **修复**：RingBuffer 缩减为 16384；改用守护线程工厂；配置 `ExceptionHandler`；`close()` 使用 5s 超时关闭并在超时后 `halt()`。

- [x] **【SDK Starter / 高危】AOP 热路径每次调用重复反射扫描与 `new MigrationClient`**
  - **位置**：`migration-sdk/migration-spring-boot-starter/src/main/java/top/bulgat/migration/sdk/starter/aop/MigrationInterceptor.java:86-119`
  - **修复**：按具体目标 `Method` 缓存方法解析结果、Handler、PostProcessor 与 `MigrationClient`。

- [x] **【Diff 服务 / 严重】Nacos 规则零缓存 + 在 `ForkJoinPool.commonPool()` 中执行阻塞 I/O**
  - **位置**：
    - `migration-diff-service/src/main/java/top/bulgat/migration/diff/application/service/DiffApplicationService.java:76-81`
    - `migration-diff-service/src/main/java/top/bulgat/migration/diff/infrastructure/repository/config/DefaultDiffRuleRepository.java:29-31`
  - **修复**：`DefaultDiffRuleRepository` 增加本地 TTL 缓存 + 配置中心 Listener 推送刷新；`DiffApplicationService` 改用独立有界线程池执行批量 Diff。

- [x] **【Diff 服务 / 严重】告警发送实际为同步阻塞 HTTP 调用**
  - **位置**：
    - `migration-diff-service/src/main/java/top/bulgat/migration/diff/application/service/DiffApplicationService.java:90-93`
    - `migration-diff-service/src/main/java/top/bulgat/migration/diff/domain/service/AlertService.java:56-127`
  - **修复**：`AlertService` 改为独立有界异步线程池（队列 256，满队列丢弃告警并记录日志），并在 `@PreDestroy` 优雅关闭。

- [x] **【Diff 服务 / 高危】`saveBatch` 逐行 INSERT 且写入后无意义反序列化**
  - **位置**：`migration-diff-service/src/main/java/top/bulgat/migration/diff/infrastructure/repository/db/DefaultDiffRecordRepository.java:74-95, 128-153`
  - **修复**：`DiffRecordDAO` 增加多行批量 `insertBatch`；`save()` 直接复用已有 `diffItems` 构建领域对象，消除多余反序列化。

- [x] **【Diff 服务 / 高危】`SORT`、`SCRIPT` 与路径正则存在严重 CPU 重复计算**
  - **位置**：
    - `migration-diff-service/src/main/java/top/bulgat/migration/diff/domain/service/DiffDomainService.java:155-177, 268, 276`
    - `migration-diff-service/src/main/java/top/bulgat/migration/diff/domain/rule/ScriptDiffRuleExecutor.java:46`
  - **修复**：排序改用 Schwartzian transform 预计算排序键且简单点路径免序列化；SpEL `Expression` 与路径正则 `Pattern` 均加入有界 LRU 缓存。

### 2. 跨模块业务与数据契约 Bug

- [x] **【Config Common / Admin / 高危】`DiffRecordDAO` 空日期 SQL 必返空集 + `LocalTime.MAX` 次日进位**
  - **位置**：
    - `migration-config-common/src/main/java/top/bulgat/migration/config/common/dal/DiffRecordDAO.java:27-28`
    - `migration-admin/migration-admin-api/src/main/java/top/bulgat/migration/admin/application/service/DiffRecordQueryApplicationService.java:124, 145`
  - **修复**：SQL 日期条件加上 `<if test='start != null'>` / `<if test='end != null'>`；结束时间改为 `LocalTime.of(23, 59, 59)` 避免 `DATETIME(0)` 进位。

- [x] **【Admin / 高危】删除迁移任务未级联删除告警规则**
  - **位置**：`migration-admin/migration-admin-api/src/main/java/top/bulgat/migration/admin/application/service/MigrationTaskApplicationService.java:220-225`
  - **修复**：删除任务时级联调用 `alertRuleRepository.deleteByMigrationKey(migrationKey)`。

- [x] **【Schema / Admin / Diff / 高危】`migration_key` 长度约束不一致（DB 64 vs 后端 DTO 128）**
  - **位置**：`docs/migration/schema.sql:6`、`CreateMigrationTaskRequest.java`、`UpdateMigrationTaskRequest.java`、`DiffExecuteRequest.java:16`
  - **修复**：Admin / Diff 所有相关 DTO 与领域校验统一收紧为最大 64 字符，与 `VARCHAR(64)` 对齐。

- [x] **【Schema / 高危】`schema.sql` 含破坏性 `DROP DATABASE` 且缺失 `(migration_key, create_time)` 联合索引**
  - **位置**：`docs/migration/schema.sql:1, 28-30`
  - **修复**：移除 `DROP DATABASE IF EXISTS migration;`，新增联合索引 `idx_migration_key_create_time (migration_key, create_time)`。

- [x] **【SDK Core / 高危】策略层多处逻辑缺陷（`postProcessor` NPE、元数据失真、重复调用旧接口/降级）**
  - **位置**：
    - `migration-sdk/migration-sdk-core/src/main/java/top/bulgat/migration/sdk/core/strategy/AbstractMigrationStrategy.java:67, 116, 189-190`
    - `migration-sdk/migration-sdk-core/src/main/java/top/bulgat/migration/sdk/core/strategy/GoLiveAllStrategy.java:32-42`
    - `migration-sdk/migration-sdk-core/src/main/java/top/bulgat/migration/sdk/core/client/MigrationClient.java:222-225`
  - **修复**：`postProcessor == null` 判空兜底；准确传递 `grayHit` 与 `fallbackTriggered`；新为主+旧异步失败走默认降级时复用后台旧接口 Future 避免重复调用；包装 `FallbackExecutionException` 防止外层 catch 二次调用降级方法。

- [x] **【Diff 服务 / 高危】Diff 算法与规则边界 Bug（`move/copy`、数字键、正则注入、`double` 容差、批量无校验）**
  - **位置**：
    - `migration-diff-service/src/main/java/top/bulgat/migration/diff/domain/service/DiffDomainService.java:215, 255-282, 294-319`
    - `migration-diff-service/src/main/java/top/bulgat/migration/diff/domain/rule/ToleranceDiffRuleExecutor.java:37-46`
    - `migration-diff-service/src/main/java/top/bulgat/migration/diff/interfaces/api/DiffController.java:21-24, 46-49`
  - **修复**：`JsonDiff` 启用 `OMIT_MOVE_OPERATION`/`OMIT_COPY_OPERATION`；按父节点类型区分数组下标与数字对象键；`toArrayWildcardRegex` 使用 `Pattern.quote` 转义；`TOLERANCE` 改用 `BigDecimal` 并拒绝 `NaN`/负容差；`DiffController` 增加 `@Validated` 与批量/载荷上限校验。

### 3. 部署与运维配置 Bug

- [x] **【Deploy / 高危】`.env.example` 配置 `SPRING_PROFILES_ACTIVE=local` 导致 Admin 启动即崩溃**
  - **位置**：`deploy/.env.example:32`
  - **修复**：改为 `SPRING_PROFILES_ACTIVE=prod` 与 `HOST_IP=host-gateway`。

- [x] **【Deploy / 高危】UI Dockerfile 缺少自定义 Nginx 配置，刷新 SPA 路由报 404**
  - **位置**：`migration-admin/migration-admin-ui/Dockerfile:17`
  - **修复**：新增 `migration-admin/migration-admin-ui/nginx.conf`（含 SPA `try_files`、`/api/` 代理与 `/api/internal/` 403 拦截）并在 Dockerfile 中启用。

- [x] **【Deploy / 高危】`docker-compose.yml` 注释 `extra_hosts`；Nginx 公网暴露内部 SDK 接口**
  - **位置**：`deploy/docker-compose.yml:25-26, 51-52`、`deploy/migration.bulgat.top.conf:19, 62-63`
  - **修复**：启用 `extra_hosts: host.docker.internal:${HOST_IP:-host-gateway}`；Nginx 拦截 `/api/internal/` 返回 403 并移除多余的 Docker `resolver`。

---

## 三、P2 中优（架构、代码卫生与构建治理）

- [x] **【Admin / 中】分页列表 N+1 且双倍拉取 Nacos**
  - **位置**：`MigrationTaskController.java:79-86`、`GrayRuleController.java:78-84`、`DiffRuleController.java:78-84`
  - **修复**：在 3 个应用服务增加单次拉取 `listPage(...)`，消除 `list` + `count` 双倍 Nacos RPC。

- [x] **【Admin / 中】Diff 记录列表投影漏查 `old_success`/`new_success`**
  - **位置**：`migration-admin/migration-admin-api/.../DefaultDiffRecordRepository.java:96-114`
  - **修复**：列表投影补齐 `oldSuccess`、`newSuccess`。

- [x] **【Config Common / 中】5 个非 MyBatis 配置中心 DAO 误标 `@Mapper`**
  - **位置**：`MigrationTaskConfigDAO`、`GrayRuleConfigDAO`、`DiffRuleConfigDAO`、`AlertRuleConfigDAO`、`AlertTemplateConfigDAO`
  - **修复**：已移除全部 5 个类上的 `@Mapper`。

- [x] **【Admin / 中】DDD 分层与 API 规范不统一**
  - **修复**：鉴权拦截器已统一返回 HTTP 401 并放行 `OPTIONS` 预检请求（接口路径为兼容现有前端保持不变）。

- [x] **【SDK Starter / 中】AOP 未处理 JDK 动态代理 & `MigrationPreWarmer` 提前初始化 `@Lazy`/`prototype` Bean**
  - **位置**：`MigrationInterceptor.java:78`、`MigrationPreWarmer.java:46-54`
  - **修复**：`MigrationInterceptor` 通过 `AopUtils.getMostSpecificMethod` 兼容 JDK 动态代理；`MigrationPreWarmer` 改用 `BeanDefinition` + `getType(beanName, false)` 跳过抽象/懒加载/非单例 Bean。

- [x] **【SDK Core / 中】`MigrationSdkProperties` 环境变量名笔误与默认占位字符串**
  - **位置**：`MigrationSdkProperties.java:23-45, 70, 76, 118`
  - **修复**：全部 11 个常量更正为 `MIGRATION_*`，默认 Token 改为空字符串。

- [x] **【Go Demo / 中】`go.mod` replace 指向空目录、Linux 路径大小写错误、`*gin.Context` 并发风险**
  - **位置**：`migration-demo-go/go.mod:5`、`config/config.go:22`、`router.go:50-63`、`handler/handler.go`
  - **修复**：修正 `config/config.json` 路径大小写并支持环境变量覆盖；`router.go` 传入 `c.Copy()` 消除并发读取 `*gin.Context` 竞态。

- [x] **【POM / 中】依赖治理问题**
  - **位置**：根 `pom.xml`、`migration-config-common/pom.xml:22-25`、`migration-diff-service/pom.xml`
  - **修复**：为 `migration-config-common` 的 `lombok` 补充 `<scope>provided</scope>` 并补充 `jackson-datatype-jsr310`；移除 `migration-diff-service` 未使用的 `javax.mail`。（注：Spring Boot 3.1.5 / HttpClient 4.5 大版本升级建议单独评估回归）。

---

## 四、P3 测试与质量门禁

- [x] **【全仓 / 高】核心模块测试缺失或被大面积注释**
  - **修复**：重命名遮蔽 JUnit `@Test` 的 `Test.java` 为 `DiffApplicationServiceTest.java`；为 `migration-config-common`、`migration-admin-api`、`migration-diff-service`、`migration-sdk-core` 补充安全/CAS/灰度/Diff/告警回归单元测试（全仓 54 个测试全部通过）。

- [x] **【全仓 / 中】缺少静态检查、CI 与容器健康检查**
  - **修复**：Admin API / Diff Service / Admin UI 三个 `Dockerfile` 均改为非 root 用户运行（Java 服务）、基于 `JAVA_OPTS` 的容器内存自适应参数并补充 `HEALTHCHECK`。（注：Checkstyle/Spotless/CI 流水线可按团队规范后续接入）。

---

## 五、前端 UI 已修复清单（`migration-admin-ui`）

- [x] **Diff 记录页日期筛选 400 Bug**（`src/views/DiffRecord/index.vue`）：日期格式改为 `YYYY-MM-DD` 匹配后端 `LocalDate`，移除无效的 `granularity` 控件。
- [x] **Diff 大盘 KPI 趋势反转 & `DAY` 粒度漏查结束日**（`src/views/DiffDashboard/index.vue`）：修正一致率增量公式、不一致数箭头颜色语义及 `DAY` 粒度 `value-format`。
- [x] **Diff 详情「定位」按钮失效 & `undefined` 响应处理**（`src/components/DiffViewer.vue`）：点击定位/路径胶囊自动滚动并高亮 Monaco DiffEditor 对应字段行。
- [x] **告警模板页图标不显示**（`src/views/AlertTemplate/index.vue`）：显式导入并绑定 `:icon="Plus"` / `:icon="Edit"`。
- [x] **重复错误弹窗与未捕获确认框取消异常**（`DiffRule/index.vue`、`AlertRule/index.vue`、`AlertTemplate/components/EditDialog.vue`、`MigrationTask/index.vue`、`GrayRule/index.vue`）。
- [x] **灰度规则列表缺少 `rule_value` 列 & `EXPRESSION` 提示错写为 SpEL**（`GrayRule/index.vue`、`constants/index.ts`、`Introduction/index.vue`）。
- [x] **告警规则页任务下拉截断（仅 100 条）**（`AlertRule/index.vue`）：改用 `useMigrationTaskStore().fetchTaskOptions()`。
- [x] **`migration_key` 输入上限与 DB 对齐**（`MigrationTask/EditDialog.vue`）：最大长度收紧为 `64`。
- [x] **路由与构建配置修复**（`vite.config.ts` `base: '/'`、`router/index.ts` 404 兜底与 chunk 刷新防死循环、`api/alertTemplate.ts` 规范 `params` 传参）。
