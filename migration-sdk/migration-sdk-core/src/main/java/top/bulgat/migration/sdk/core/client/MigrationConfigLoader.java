package top.bulgat.migration.sdk.core.client;

import java.util.Collections;
import java.util.List;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import top.bulgat.migration.sdk.core.model.GrayConfig;
import top.bulgat.migration.sdk.core.model.MigrationConfig;
import top.bulgat.migration.sdk.core.model.MigrationTaskStatus;
import top.bulgat.migration.sdk.core.spi.ConfigClient;

/**
 * 负责安全拉取迁移任务配置、灰度规则并执行异常降级解析。
 */
final class MigrationConfigLoader {

    private static final Logger log = LoggerFactory.getLogger(MigrationConfigLoader.class);

    private final String migrationKey;
    private final ConfigClient configClient;

    MigrationConfigLoader(String migrationKey, ConfigClient configClient) {
        this.migrationKey = migrationKey;
        this.configClient = configClient;
    }

    /**
     * 拉取最新迁移配置，失败时安全降级为 OLD 阶段。
     */
    MigrationConfig loadLatestConfig() {
        try {
            MigrationConfig latestConfig = configClient.getMigrationConfig(migrationKey);
            if (latestConfig == null) {
                return fallbackOldConfig();
            }
            if (latestConfig.getMigrationKey() == null || latestConfig.getMigrationKey().isBlank()) {
                latestConfig.setMigrationKey(migrationKey);
            }
            if (latestConfig.getStatus() == null) {
                latestConfig.setStatus(MigrationTaskStatus.OLD.getCode());
            }
            return latestConfig;
        } catch (Exception ex) {
            log.warn("load 迁移配置 failed, fallback to OLD, migrationKey={}", migrationKey, ex);
            return fallbackOldConfig();
        }
    }

    /**
     * 拉取灰度规则列表，失败或为空时返回空列表。
     */
    List<GrayConfig> loadGrayRules() {
        try {
            List<GrayConfig> rules = configClient.getGrayRules(migrationKey);
            return rules == null ? Collections.emptyList() : rules;
        } catch (Exception ex) {
            log.warn("load 灰度规则 failed, migrationKey={}", migrationKey, ex);
            return Collections.emptyList();
        }
    }

    /**
     * 将状态码解析为迁移状态枚举，无效时降级为 OLD。
     */
    MigrationTaskStatus resolveStatus(Integer statusCode) {
        if (statusCode == null) {
            return MigrationTaskStatus.OLD;
        }
        try {
            return MigrationTaskStatus.fromCode(statusCode);
        } catch (Exception ex) {
            log.warn("invalid migration status code, migrationKey={}, statusCode={}", migrationKey, statusCode);
            return MigrationTaskStatus.OLD;
        }
    }

    private MigrationConfig fallbackOldConfig() {
        return MigrationConfig.builder()
                .migrationKey(migrationKey)
                .status(MigrationTaskStatus.OLD.getCode())
                .build();
    }
}
