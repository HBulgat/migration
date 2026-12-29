package top.bulgat.migration.sdk.starter.config;

import java.util.List;
import java.util.Objects;
import org.springframework.boot.autoconfigure.condition.ConditionalOnMissingBean;
import org.springframework.boot.autoconfigure.condition.ConditionalOnProperty;
import org.springframework.boot.context.properties.EnableConfigurationProperties;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import top.bulgat.migration.sdk.core.config.CachedConfigClient;
import top.bulgat.migration.sdk.core.config.HttpConfigClient;
import top.bulgat.migration.sdk.core.config.MigrationSdkProperties;
import top.bulgat.migration.sdk.core.diff.DisruptorDiffServiceCaller;
import top.bulgat.migration.sdk.core.gray.DefaultGrayMatcher;
import top.bulgat.migration.sdk.core.model.GrayConfig;
import top.bulgat.migration.sdk.core.model.MigrationConfig;
import top.bulgat.migration.sdk.core.model.MigrationTaskStatus;
import top.bulgat.migration.sdk.core.spi.ConfigClient;
import top.bulgat.migration.sdk.core.spi.DiffServiceCaller;
import top.bulgat.migration.sdk.core.spi.GrayMatcher;
import top.bulgat.migration.sdk.core.strategy.MigrationStrategyRegistry;
import top.bulgat.migration.sdk.starter.aop.MigrationAnnotationAdvisor;
import top.bulgat.migration.sdk.starter.aop.MigrationInterceptor;

/**
 * 迁移 Starter 自动装配。
 */
@Configuration(proxyBeanMethods = false)
@EnableConfigurationProperties(MigrationProperties.class)
@ConditionalOnProperty(prefix = "migration", name = "enabled", havingValue = "true", matchIfMissing = true)
public class MigrationAutoConfiguration {

    /**
     * 默认配置客户端。
     */
    @Bean
    @ConditionalOnMissingBean
    public ConfigClient configClient(MigrationProperties properties) {
        MigrationSdkProperties sdkProperties = properties.toSdkProperties();
        if (Boolean.FALSE.equals(sdkProperties.getConfigCenterEnable())) {
            return new ConfigClient() {
                @Override
                public MigrationConfig getMigrationConfig(String migrationKey) {
                    return MigrationConfig.builder()
                            .migrationKey(migrationKey)
                            .status(MigrationTaskStatus.OLD.getCode())
                            .build();
                }

                @Override
                public List<GrayConfig> getGrayRules(String migrationKey) {
                    return List.of();
                }
            };
        }
        ConfigClient configClient = new HttpConfigClient(sdkProperties);
        if (Objects.equals(Boolean.TRUE, sdkProperties.getConfigCenterCacheEnable())) {
            return new CachedConfigClient(configClient, sdkProperties.getConfigCenterCacheRefreshIntervalSeconds());
        }
        return configClient;
    }

    /**
     * 默认 Diff 调用器。
     */
    @Bean
    @ConditionalOnMissingBean
    public DiffServiceCaller diffServiceCaller(MigrationProperties properties) {
        MigrationSdkProperties sdkProperties = properties.toSdkProperties();
        if (Boolean.FALSE.equals(sdkProperties.getDiffServiceEnable())) {
            return request -> { };
        }
        return new DisruptorDiffServiceCaller(sdkProperties);
    }

    /**
     * 默认灰度匹配器。
     */
    @Bean
    @ConditionalOnMissingBean
    public GrayMatcher grayMatcher() {
        return new DefaultGrayMatcher();
    }

    /**
     * 默认策略注册表。
     */
    @Bean
    @ConditionalOnMissingBean
    public MigrationStrategyRegistry migrationStrategyRegistry() {
        return MigrationStrategyRegistry.defaultRegistry();
    }

    /**
     * 注解方法拦截器。
     */
    @Bean
    public MigrationInterceptor migrationInterceptor(
            ConfigClient configClient,
            DiffServiceCaller diffServiceCaller,
            GrayMatcher grayMatcher,
            MigrationStrategyRegistry strategyRegistry,
            MigrationProperties properties) {
        return new MigrationInterceptor(
                configClient, diffServiceCaller, grayMatcher, strategyRegistry, properties);
    }

    /**
     * 注解顾问：将 @Migration 与拦截器绑定。
     */
    @Bean
    public MigrationAnnotationAdvisor migrationAnnotationAdvisor(MigrationInterceptor interceptor) {
        return new MigrationAnnotationAdvisor(interceptor);
    }

    /**
     * 配置预热器。
     */
    @Bean
    public MigrationPreWarmer migrationPreWarmer(ConfigClient configClient) {
        return new MigrationPreWarmer(configClient);
    }
}
