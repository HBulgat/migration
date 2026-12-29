package top.bulgat.migration.sdk.core.config;

import java.util.List;
import java.util.Set;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.Executors;
import java.util.concurrent.ScheduledExecutorService;
import java.util.concurrent.TimeUnit;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import top.bulgat.migration.sdk.core.model.GrayConfig;
import top.bulgat.migration.sdk.core.model.MigrationConfig;
import top.bulgat.migration.sdk.core.spi.ConfigClient;

/**
 * 带有本地定时缓存和首次同步懒加载能力的 ConfigClient 装饰器。
 */
public class CachedConfigClient implements ConfigClient {

    private static final Logger log = LoggerFactory.getLogger(CachedConfigClient.class);

    private static final long FAILURE_BACKOFF_MS = 5000L;

    private final ConfigClient delegate;
    private final ConcurrentHashMap<String, MigrationConfig> statusCache = new ConcurrentHashMap<>();
    private final ConcurrentHashMap<String, List<GrayConfig>> rulesCache = new ConcurrentHashMap<>();
    private final ConcurrentHashMap<String, Long> statusFailureBackoff = new ConcurrentHashMap<>();
    private final ConcurrentHashMap<String, Long> rulesFailureBackoff = new ConcurrentHashMap<>();
    private final ConcurrentHashMap<String, Object> keyLocks = new ConcurrentHashMap<>();
    private final Set<String> trackedKeys = ConcurrentHashMap.newKeySet();
    private final ScheduledExecutorService scheduler;

    public CachedConfigClient(ConfigClient delegate, int refreshIntervalSeconds) {
        this.delegate = delegate;
        int safeInterval = refreshIntervalSeconds > 0 ? refreshIntervalSeconds : 60;
        this.scheduler = Executors.newSingleThreadScheduledExecutor(r -> {
            Thread t = new Thread(r, "migration-config-refresher");
            t.setDaemon(true);
            return t;
        });

        // 启动后台定时轮询所有注册过的 key
        this.scheduler.scheduleAtFixedRate(
                this::refreshAll,
                safeInterval,
                safeInterval,
                TimeUnit.SECONDS);
    }

    @Override
    public MigrationConfig getMigrationConfig(String migrationKey) {
        trackedKeys.add(migrationKey);
        MigrationConfig cached = statusCache.get(migrationKey);
        if (cached != null) {
            return cached;
        }
        Long failedAt = statusFailureBackoff.get(migrationKey);
        if (failedAt != null && System.currentTimeMillis() - failedAt < FAILURE_BACKOFF_MS) {
            return null;
        }
        Object lock = keyLocks.computeIfAbsent(migrationKey, k -> new Object());
        synchronized (lock) {
            cached = statusCache.get(migrationKey);
            if (cached != null) {
                return cached;
            }
            failedAt = statusFailureBackoff.get(migrationKey);
            if (failedAt != null && System.currentTimeMillis() - failedAt < FAILURE_BACKOFF_MS) {
                return null;
            }
            try {
                MigrationConfig loaded = delegate.getMigrationConfig(migrationKey);
                if (loaded != null) {
                    statusCache.put(migrationKey, loaded);
                    statusFailureBackoff.remove(migrationKey);
                }
                return loaded;
            } catch (Exception ex) {
                statusFailureBackoff.put(migrationKey, System.currentTimeMillis());
                log.error("[Migration-SDK] Failed to lazy load status for {}, wait for next background refresh.",
                        migrationKey, ex);
                return null;
            }
        }
    }

    @Override
    public List<GrayConfig> getGrayRules(String migrationKey) {
        trackedKeys.add(migrationKey);
        List<GrayConfig> cached = rulesCache.get(migrationKey);
        if (cached != null) {
            return cached;
        }
        Long failedAt = rulesFailureBackoff.get(migrationKey);
        if (failedAt != null && System.currentTimeMillis() - failedAt < FAILURE_BACKOFF_MS) {
            return List.of();
        }
        Object lock = keyLocks.computeIfAbsent(migrationKey, k -> new Object());
        synchronized (lock) {
            cached = rulesCache.get(migrationKey);
            if (cached != null) {
                return cached;
            }
            failedAt = rulesFailureBackoff.get(migrationKey);
            if (failedAt != null && System.currentTimeMillis() - failedAt < FAILURE_BACKOFF_MS) {
                return List.of();
            }
            try {
                List<GrayConfig> loaded = delegate.getGrayRules(migrationKey);
                List<GrayConfig> safeLoaded = loaded == null ? List.of() : loaded;
                rulesCache.put(migrationKey, safeLoaded);
                rulesFailureBackoff.remove(migrationKey);
                return safeLoaded;
            } catch (Exception ex) {
                rulesFailureBackoff.put(migrationKey, System.currentTimeMillis());
                log.error("[Migration-SDK] Failed to lazy load gray rules for {}, wait for next background refresh.",
                        migrationKey, ex);
                return List.of();
            }
        }
    }

    private void refreshAll() {
        for (String key : trackedKeys) {
            try {
                MigrationConfig config = delegate.getMigrationConfig(key);
                if (config != null) {
                    statusCache.put(key, config);
                }
            } catch (Exception ex) {
                log.error("[Migration-SDK] Background refresh failed for migration status. key={}", key, ex);
            }

            try {
                List<GrayConfig> rules = delegate.getGrayRules(key);
                if (rules != null) {
                    rulesCache.put(key, rules);
                }
            } catch (Exception ex) {
                log.error("[Migration-SDK] Background refresh failed for gray rules. key={}", key, ex);
            }
        }
    }

    @Override
    public void close() {
        scheduler.shutdownNow();
        if (delegate instanceof AutoCloseable) {
            try {
                ((AutoCloseable) delegate).close();
            } catch (Exception ex) {
                log.error("[Migration-SDK] Failed to close delegate config client", ex);
            }
        }
    }
}
