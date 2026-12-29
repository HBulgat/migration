# Integrating Migration SDK (Go & Java)

Both SDKs fetch task stages and grayscale rules from `migration-server` (`POST /api/internal/sdk/migration_task/query`, `GET /api/internal/sdk/gray_rule/list`) and report async diffs to `POST /api/v1/diff` using the `X-Internal-Token` header. Neither SDK connects to Nacos or MySQL directly.

---

## Go Service Integration (`migration-sdk-go`)

### 1. Install Dependency

```bash
go get github.com/HBulgat/migration-sdk-go
```

For local monorepo development, add a `replace` directive in `go.mod`:

```go
replace github.com/HBulgat/migration-sdk-go => ../../migration-sdk/migration-sdk-go
```

### 2. Initialize Client

Create one shared `*migration.Client` at startup and `defer client.Close()` on shutdown:

```go
import migration "github.com/HBulgat/migration-sdk-go"

client := migration.NewClient(&migration.Config{
	ConfigCenterClient: migration.ConfigCenterClientConfig{
		Enable:                      true,
		Address:                     "http://127.0.0.1:8080",
		InternalToken:               "MIGRATION_DEFAULT_SDK_TOKEN",
		TimeoutSeconds:              3,
		CacheEnable:                 true,
		CacheRefreshIntervalSeconds: 5,
	},
	DiffReporter: migration.DiffReporterConfig{
		Enable:         true,
		Address:        "http://127.0.0.1:8080",
		InternalToken:  "MIGRATION_DEFAULT_SDK_TOKEN",
		TimeoutSeconds: 3,
		QueueSize:      4096,
		WorkerCount:    4,
	},
	AsyncWaitTimeoutSeconds: 5,
})
defer client.Close()
```

### 3. Wrap Old & New Implementations

Use `client.Wrap` (untyped) or `migration.WrapTyped[Req, Resp]` (type-safe generics). Pass `traceId` in the `paramHandler` map to correlate Diff Records with request traces; if omitted, the SDK generates a `tr-<hex>` ID automatically.

```go
wrapped := client.Wrap(
	"order-detail-query", // must match migration_key in migration-server
	func(args ...interface{}) map[string]interface{} {
		userID := args[0].(string)
		traceID := args[2].(string)
		return map[string]interface{}{
			"userId":  userID,  // matched by PERCENTAGE/WHITELIST/BLACKLIST
			"traceId": traceID, // propagated to diff_record.trace_id
		}
	},
	nil, // optional PostProcessor
	func(args ...interface{}) (interface{}, error) {
		return legacySvc.GetOrder(args[0].(string), args[1].(string))
	},
	func(args ...interface{}) (interface{}, error) {
		return v2Svc.GetOrder(args[0].(string), args[1].(string))
	},
	nil, // optional fallbackFunc
)

res, err := wrapped(userID, orderID, traceID)
```

---

## Java Service Integration (Spring Boot 3 / Java 17+)

### 1. Add Maven Dependency

```xml
<dependency>
    <groupId>top.bulgat</groupId>
    <artifactId>migration-spring-boot-starter</artifactId>
    <version>1.0-SNAPSHOT</version>
</dependency>
```

### 2. Enable Auto-Configuration & Configure `application.yml`

`@EnableMigration` is **required** (the starter does not use `AutoConfiguration.imports`):

```java
@EnableMigration
@SpringBootApplication
public class InventoryApplication {
    public static void main(String[] args) {
        SpringApplication.run(InventoryApplication.class, args);
    }
}
```

`application.yml`:

```yaml
migration:
  config-center-client:
    enable: true
    address: ${MIGRATION_SERVER_ADDR:http://127.0.0.1:8080}
    internal-token: ${MIGRATION_INTERNAL_TOKEN:MIGRATION_DEFAULT_SDK_TOKEN}
    timeout: 5000
    cache-enable: true
    cache-refresh-interval-seconds: 5
  diff-service-caller:
    enable: true
    address: ${MIGRATION_SERVER_ADDR:http://127.0.0.1:8080}
    internal-token: ${MIGRATION_INTERNAL_TOKEN:MIGRATION_DEFAULT_SDK_TOKEN}
    timeout: 5000
    worker-pool-size: 4
```

### 3. Implement `ParamHandler` & Annotate Entry Method

```java
@Component
public class InventoryParamHandler implements ParamHandler {
    @Override
    public Map<String, Object> build(Object... args) {
        Map<String, Object> params = new HashMap<>();
        params.put("userId", args[1]);
        return params;
    }
}
```

Annotate the facade method with `@Migration` (note exact spelling `fallBackMethod` with capital `B`; method descriptors support `methodName`, `beanName#methodName`, or `beanName.methodName`):

```java
@Service
public class InventoryMigrationFacade {

    @Migration(
        key = "inventory-check-query",
        oldMethod = "inventoryLegacyService#check",
        newMethod = "inventoryV2Service#check",
        fallBackMethod = "fallbackCheck",
        paramHandler = InventoryParamHandler.class
    )
    public InventoryResponse check(String skuId, String userId) {
        return null; // intercepted by MigrationAspect
    }

    public InventoryResponse fallbackCheck(String skuId, String userId, Exception e) {
        return legacyService.check(skuId, userId);
    }
}
```

### 4. Propagate Trace ID (Optional but Recommended)

Add a `OncePerRequestFilter` that reads `X-Trace-Id` (or generates `tr-<uuid>`) and stores it in `ThreadContext.setTraceId(traceId)` (cleared in `finally`) so every reported `diff_record` carries the request trace ID.

---

## Integration Checklist

1. Create the matching task in `migration-server` (`migration task create <key> --status 1`) before deploying.
2. Confirm `internal-token` matches `MIGRATION_AUTH_INTERNAL_TOKEN` on `migration-server`.
3. Grayscale subject extraction looks up `userId`, `user_id`, `uid`, `id` in order from `ParamHandler` output.
4. On config fetch failure, both SDKs safely degrade to Stage `1` (`OLD`) with empty gray rules.
