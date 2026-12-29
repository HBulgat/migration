package top.bulgat.migration.sdk.starter.config;

import lombok.Data;
import org.springframework.boot.context.properties.ConfigurationProperties;
import top.bulgat.common.base.util.StringUtils;
import top.bulgat.migration.sdk.core.config.MigrationSdkProperties;

/**
 * Starter 配置项。
 */
@Data
@ConfigurationProperties(prefix = "migration")
public class MigrationProperties {

        private ConfigCenterClientProperties configCenterClient = new ConfigCenterClientProperties();
        private DiffServiceCallerProperties diffServiceCaller = new DiffServiceCallerProperties();

        @Data
        public static class ConfigCenterClientProperties {
                private boolean enable = true;
                private String address;
                private String internalToken;
                private int timeout = 5000;
                private boolean cacheEnable = true;
                private int cacheRefreshIntervalSeconds = 30;
        }

        @Data
        public static class DiffServiceCallerProperties {
                private boolean enable = true;
                private String address;
                private int timeout = 5000;
                private String internalToken;
                private int workerPoolSize = 4;
                private int maxConnections = 100;
        }

        /**
         * 转换为核心 SDK 配置。
         *
         * @return 核心 SDK 配置
         */
        public MigrationSdkProperties toSdkProperties() {
                MigrationSdkProperties fromEnv = MigrationSdkProperties.fromEnv();
                return MigrationSdkProperties.builder()
                        .configCenterEnable(configCenterClient == null
                                        ? fromEnv.getConfigCenterEnable()
                                        : configCenterClient.enable)
                        .configCenterAddress(configCenterClient == null || StringUtils.isBlank(configCenterClient.address)
                                        ? fromEnv.getConfigCenterAddress()
                                        : configCenterClient.address)
                        .configCenterInternalToken(configCenterClient == null || StringUtils.isBlank(configCenterClient.internalToken)
                                        ? fromEnv.getConfigCenterInternalToken()
                                        : configCenterClient.internalToken)
                        .configCenterTimeout(configCenterClient == null || configCenterClient.timeout <= 0
                                        ? fromEnv.getConfigCenterTimeout()
                                        : configCenterClient.timeout)
                        .configCenterCacheEnable(configCenterClient == null
                                        ? fromEnv.getConfigCenterCacheEnable()
                                        : configCenterClient.cacheEnable)
                        .configCenterCacheRefreshIntervalSeconds(configCenterClient == null || configCenterClient.cacheRefreshIntervalSeconds <= 0
                                        ? fromEnv.getConfigCenterCacheRefreshIntervalSeconds()
                                        : configCenterClient.cacheRefreshIntervalSeconds)
                        .diffServiceEnable(diffServiceCaller == null
                                        ? fromEnv.getDiffServiceEnable()
                                        : diffServiceCaller.enable)
                        .diffServiceAddress(diffServiceCaller == null || StringUtils.isBlank(diffServiceCaller.address)
                                        ? fromEnv.getDiffServiceAddress()
                                        : diffServiceCaller.address)
                        .diffServiceInternalToken(diffServiceCaller == null || StringUtils.isBlank(diffServiceCaller.internalToken)
                                        ? fromEnv.getDiffServiceInternalToken()
                                        : diffServiceCaller.internalToken)
                        .diffServiceTimeout(diffServiceCaller == null || diffServiceCaller.timeout <= 0
                                        ? fromEnv.getDiffServiceTimeout()
                                        : diffServiceCaller.timeout)
                        .diffServiceWorkerCount(diffServiceCaller == null || diffServiceCaller.workerPoolSize <= 0
                                        ? fromEnv.getDiffServiceWorkerCount()
                                        : diffServiceCaller.workerPoolSize)
                        .diffServiceMaxConnections(diffServiceCaller == null || diffServiceCaller.maxConnections <= 0
                                        ? fromEnv.getDiffServiceMaxConnections()
                                        : diffServiceCaller.maxConnections)
                        .build();
        }
}
