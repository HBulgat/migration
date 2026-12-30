package top.bulgat.migration.sdk.starter.aop;

import java.lang.reflect.Method;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.LinkedBlockingQueue;
import java.util.concurrent.ThreadPoolExecutor;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.function.BiFunction;
import java.util.function.Function;
import org.aopalliance.intercept.MethodInterceptor;
import org.aopalliance.intercept.MethodInvocation;
import org.springframework.aop.support.AopUtils;
import org.springframework.beans.factory.DisposableBean;
import org.springframework.context.ApplicationContext;
import org.springframework.context.ApplicationContextAware;
import org.springframework.core.annotation.AnnotationUtils;
import org.springframework.lang.NonNull;
import top.bulgat.migration.sdk.core.client.MigrationClient;
import top.bulgat.migration.sdk.core.extension.DiffPostProcessor;
import top.bulgat.migration.sdk.core.function.ParamHandler;
import top.bulgat.migration.sdk.core.model.MigrationConfig;
import top.bulgat.migration.sdk.core.spi.ConfigClient;
import top.bulgat.migration.sdk.core.spi.DiffServiceCaller;
import top.bulgat.migration.sdk.core.spi.GrayMatcher;
import top.bulgat.migration.sdk.core.strategy.MigrationStrategyRegistry;
import top.bulgat.migration.sdk.starter.annotation.Migration;
import top.bulgat.migration.sdk.starter.aop.MigrationMethodResolver.ResolvedMethod;
import top.bulgat.migration.sdk.starter.config.MigrationProperties;

/**
 * 迁移注解方法拦截器。
 * 负责缓存注解元数据、管理隔离线程池，并委托 {@link MigrationClient} 按迁移状态路由执行。
 */
public class MigrationInterceptor implements MethodInterceptor, ApplicationContextAware, DisposableBean {

    private final ConfigClient configClient;
    private final DiffServiceCaller diffServiceCaller;
    private final GrayMatcher grayMatcher;
    private final MigrationStrategyRegistry strategyRegistry;
    private final MigrationProperties migrationProperties;
    private final MigrationMethodResolver methodResolver = new MigrationMethodResolver();
    private final Map<String, ExecutorService> executorCache = new ConcurrentHashMap<>();
    private final Map<Method, CachedMigrationMeta> metadataCache = new ConcurrentHashMap<>();

    private ApplicationContext applicationContext;

    public MigrationInterceptor(
            ConfigClient configClient,
            DiffServiceCaller diffServiceCaller,
            GrayMatcher grayMatcher,
            MigrationStrategyRegistry strategyRegistry,
            MigrationProperties migrationProperties) {
        this.configClient = configClient;
        this.diffServiceCaller = diffServiceCaller;
        this.grayMatcher = grayMatcher;
        this.strategyRegistry = strategyRegistry;
        this.migrationProperties = migrationProperties;
    }

    @Override
    public Object invoke(MethodInvocation invocation) throws Throwable {
        Object target = invocation.getThis();
        if (target == null) {
            return invocation.proceed();
        }

        Method entryMethod = invocation.getMethod();
        Class<?> targetClass = AopUtils.getTargetClass(target);
        Method specificMethod = AopUtils.getMostSpecificMethod(entryMethod, targetClass);

        Migration migration = AnnotationUtils.findAnnotation(specificMethod, Migration.class);
        if (migration == null) {
            migration = AnnotationUtils.findAnnotation(entryMethod, Migration.class);
        }
        if (migration == null) {
            return invocation.proceed();
        }

        Object[] args = invocation.getArguments();
        final Migration resolvedMigration = migration;
        CachedMigrationMeta meta = metadataCache.computeIfAbsent(
                specificMethod,
                m -> buildMigrationMeta(target, specificMethod, resolvedMigration));

        Object oldTarget = meta.oldMethod().fixedTarget() != null ? meta.oldMethod().fixedTarget() : target;
        Object newTarget = meta.newMethod().fixedTarget() != null ? meta.newMethod().fixedTarget() : target;

        Function<Object[], Object> oldInvoker = methodResolver.invokeFunction(oldTarget, meta.oldMethod().method());
        Function<Object[], Object> newInvoker = methodResolver.invokeFunction(newTarget, meta.newMethod().method());
        BiFunction<Object[], Exception, Object> fallbackInvoker = meta.fallbackMethod() == null
                ? null
                : methodResolver.invokeFallbackFunction(
                        meta.fallbackMethod().fixedTarget() != null ? meta.fallbackMethod().fixedTarget() : target,
                        meta.fallbackMethod().method(),
                        specificMethod.getParameterCount());

        return meta.client().wrap(oldInvoker, newInvoker, fallbackInvoker, meta.paramHandler(), meta.postProcessor())
                .apply(args);
    }

    private CachedMigrationMeta buildMigrationMeta(Object target, Method entryMethod, Migration migration) {
        ResolvedMethod oldMethod = methodResolver.resolveTargetMethod(
                applicationContext, target, migration.oldMethod(), entryMethod.getParameterTypes(), false);
        ResolvedMethod newMethod = methodResolver.resolveTargetMethod(
                applicationContext, target, migration.newMethod(), entryMethod.getParameterTypes(), false);
        ResolvedMethod fallbackMethod = migration.fallBackMethod().isBlank()
                ? null
                : methodResolver.resolveTargetMethod(
                        applicationContext, target, migration.fallBackMethod(), entryMethod.getParameterTypes(), true);

        ParamHandler paramHandler = methodResolver.resolveParamHandler(applicationContext, migration.paramHandler());
        DiffPostProcessor postProcessor = methodResolver.resolvePostProcessor(applicationContext, migration.postProcessor());
        ExecutorService executorService = resolveExecutor(entryMethod, migration);

        MigrationClient client = new MigrationClient(
                MigrationConfig.builder().migrationKey(migration.key()).build(),
                configClient,
                diffServiceCaller,
                grayMatcher,
                strategyRegistry,
                executorService);

        return new CachedMigrationMeta(oldMethod, newMethod, fallbackMethod, paramHandler, postProcessor, client);
    }

    private ExecutorService resolveExecutor(Method method, Migration migration) {
        String key = method.toGenericString();
        return executorCache.computeIfAbsent(key, k -> {
            int corePoolSize = Math.max(1, migration.corePoolSize());
            int maxPoolSize = Math.max(corePoolSize, migration.maxPoolSize());
            int queueCapacity = Math.max(1, migration.queueCapacity());
            String prefix = migration.threadNamePrefix() == null || migration.threadNamePrefix().isBlank()
                    ? "migration-"
                    : migration.threadNamePrefix();
            AtomicInteger index = new AtomicInteger(1);
            return new ThreadPoolExecutor(
                    corePoolSize,
                    maxPoolSize,
                    60,
                    TimeUnit.SECONDS,
                    new LinkedBlockingQueue<>(queueCapacity),
                    runnable -> {
                        Thread thread = new Thread(runnable);
                        thread.setDaemon(true);
                        thread.setName(prefix + index.getAndIncrement());
                        return thread;
                    },
                    new ThreadPoolExecutor.AbortPolicy());
        });
    }

    @Override
    public void setApplicationContext(@NonNull ApplicationContext applicationContext) {
        this.applicationContext = applicationContext;
    }

    @Override
    public void destroy() {
        for (ExecutorService executor : executorCache.values()) {
            executor.shutdown();
        }
    }

    private record CachedMigrationMeta(
            ResolvedMethod oldMethod,
            ResolvedMethod newMethod,
            ResolvedMethod fallbackMethod,
            ParamHandler paramHandler,
            DiffPostProcessor postProcessor,
            MigrationClient client) {
    }
}
