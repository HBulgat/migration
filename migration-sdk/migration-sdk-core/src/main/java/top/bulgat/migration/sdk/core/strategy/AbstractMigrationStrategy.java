package top.bulgat.migration.sdk.core.strategy;

import com.alibaba.fastjson2.JSON;
import java.util.Map;
import java.util.concurrent.CompletableFuture;
import java.util.concurrent.RejectedExecutionException;
import java.util.function.Function;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import top.bulgat.common.base.thread.ThreadContext;
import top.bulgat.migration.sdk.core.model.DiffRequest;
import top.bulgat.migration.sdk.core.extension.DiffPostProcessor;
import top.bulgat.migration.sdk.core.support.InvocationResult;
import top.bulgat.migration.sdk.core.support.OldInvocationFailedException;

/**
 * 基础迁移策略，提供共享的方法安全调用、并发调用以及Diff异步上报等辅助功能。
 */
public abstract class AbstractMigrationStrategy implements MigrationStrategy {

    private static final Logger log = LoggerFactory.getLogger(AbstractMigrationStrategy.class);

    /**
     * 安全地调用指定方法，并记录方法执行的耗时。
     *
     * @param method 待调用的具体方法引用
     * @param args   方法入参
     * @param <T>    返回值类型
     * @return 包含调用结果及耗时的InvocationResult对象
     */
    protected <T> InvocationResult<T> invokeSafely(Function<Object[], T> method, Object[] args) {
        long start = System.currentTimeMillis();
        try {
            return InvocationResult.success(method.apply(args), System.currentTimeMillis() - start);
        } catch (Exception ex) {
            return InvocationResult.failure(ex, System.currentTimeMillis() - start);
        }
    }

    /**
     * 在调用线程（主线程）执行旧接口，在异步线程执行新接口进行 Diff。
     * 遵循主线程零阻塞原则，执行完旧接口即刻返回。
     *
     * @param context        执行上下文
     * @param grayParam 灰度参数
     * @param <T>            返回值类型
     * @return 仅包含旧接口调用结果的 ConcurrentInvocationResult
     */
    protected <T> ConcurrentInvocationResult<T> invokeOldMainNewAsync(
            MigrationExecutionContext<T> context,
            Map<String, Object> grayParam) {
        return invokeOldMainNewAsync(context, grayParam, false);
    }

    protected <T> ConcurrentInvocationResult<T> invokeOldMainNewAsync(
            MigrationExecutionContext<T> context,
            Map<String, Object> grayParam,
            boolean grayHit) {
        String traceId = ThreadContext.getTraceId();
        Object[] args = context.getArgs() == null ? new Object[0] : context.getArgs();

        CompletableFuture<InvocationResult<T>> oldResultFuture = new CompletableFuture<>();

        try {
            CompletableFuture.runAsync(() -> {
                try {
                    ThreadContext.setTraceId(traceId);
                    InvocationResult<T> newResult = invokeSafely(context.getNewMethod(), args);
                    InvocationResult<T> oldResult = oldResultFuture.get(5, java.util.concurrent.TimeUnit.SECONDS);
                    boolean fallbackTriggered = oldResult != null && !oldResult.isSuccess();
                    sendDiffAsync(context, oldResult, newResult, grayParam, grayHit, fallbackTriggered);
                } catch (Exception ex) {
                    log.warn("background diff task failed, migrationKey={}", context.getMigrationKey(), ex);
                } finally {
                    ThreadContext.clear();
                }
            }, context.getExecutorService());
        } catch (RejectedExecutionException e) {
            log.warn("[Migration-SDK] Background task rejected for migrationKey={}, skipping async diff.",
                    context.getMigrationKey());
        }

        InvocationResult<T> oldResult = null;
        try {
            oldResult = invokeSafely(context.getOldMethod(), args);
        } finally {
            oldResultFuture.complete(oldResult);
        }

        return new ConcurrentInvocationResult<>(oldResult, null, null);
    }

    protected <T> ConcurrentInvocationResult<T> invokeNewMainOldAsync(
            MigrationExecutionContext<T> context,
            Map<String, Object> grayParam) {
        return invokeNewMainOldAsync(context, grayParam, false);
    }

    protected <T> ConcurrentInvocationResult<T> invokeNewMainOldAsync(
            MigrationExecutionContext<T> context,
            Map<String, Object> grayParam,
            boolean grayHit) {
        String traceId = ThreadContext.getTraceId();
        Object[] args = context.getArgs() == null ? new Object[0] : context.getArgs();

        CompletableFuture<InvocationResult<T>> newResultFuture = new CompletableFuture<>();
        CompletableFuture<InvocationResult<T>> oldResultFuture = new CompletableFuture<>();

        try {
            CompletableFuture.runAsync(() -> {
                try {
                    ThreadContext.setTraceId(traceId);
                    InvocationResult<T> oldResult = invokeSafely(context.getOldMethod(), args);
                    oldResultFuture.complete(oldResult);
                    InvocationResult<T> newResult = newResultFuture.get(5, java.util.concurrent.TimeUnit.SECONDS);
                    boolean fallbackTriggered = newResult != null && !newResult.isSuccess();
                    sendDiffAsync(context, oldResult, newResult, grayParam, grayHit, fallbackTriggered);
                } catch (Exception ex) {
                    oldResultFuture.completeExceptionally(ex);
                    log.warn("background diff task failed, migrationKey={}", context.getMigrationKey(), ex);
                } finally {
                    ThreadContext.clear();
                }
            }, context.getExecutorService());
        } catch (RejectedExecutionException e) {
            oldResultFuture.completeExceptionally(e);
            log.warn("[Migration-SDK] Background task rejected for migrationKey={}, skipping async diff.",
                    context.getMigrationKey());
        }

        InvocationResult<T> newResult = null;
        try {
            newResult = invokeSafely(context.getNewMethod(), args);
        } finally {
            newResultFuture.complete(newResult);
        }

        return new ConcurrentInvocationResult<>(null, newResult, oldResultFuture);
    }

    /**
     * 当新为主 + 旧异步阶段新接口失败时，若为默认降级则复用后台已发起的旧接口结果，避免重复调用旧接口。
     */
    protected <T> T executeFallbackAfterNewFailedWithAsyncOld(
            MigrationExecutionContext<T> context,
            ConcurrentInvocationResult<T> concurrentResult) {
        Exception newError = concurrentResult.newResult().error();
        if (context.isDefaultOldFallback() && concurrentResult.oldResultFuture() != null) {
            try {
                InvocationResult<T> oldResult = concurrentResult.oldResultFuture()
                        .get(5, java.util.concurrent.TimeUnit.SECONDS);
                if (oldResult != null) {
                    if (oldResult.isSuccess()) {
                        return oldResult.value();
                    }
                    throw new OldInvocationFailedException(oldResult.error());
                }
            } catch (OldInvocationFailedException ex) {
                throw ex;
            } catch (Exception ex) {
                log.warn("await async old result for fallback failed, falling back to direct invocation, migrationKey={}",
                        context.getMigrationKey(), ex);
            }
        }
        return executeFallback(context, newError);
    }

    /**
     * 执行降级方法。
     *
     * @param context 执行上下文
     * @param ex      触发降级的异常信息
     * @param <T>     返回值类型
     * @return 降级处理结果
     */
    protected <T> T executeFallback(MigrationExecutionContext<T> context, Exception ex) {
        try {
            return context.getFallbackMethod().apply(context.getArgs(), ex);
        } catch (RuntimeException fallbackEx) {
            throw new FallbackExecutionException(fallbackEx);
        }
    }

    /**
     * 当旧接口方法已经执行且失败时，处理降级逻辑。
     * <p>
     * 对于默认的降级处理（即再次调用旧接方法），为避免重复抛出相同的异常，
     * 会通过抛出一个指定类型的标志异常（OldInvocationFailedException）来传递该错误。
     *
     * @param context  执行上下文
     * @param oldError 旧方法调用产生的异常
     * @param <T>      返回值类型
     * @return 降级执行结果
     */
    protected <T> T executeFallbackAfterOldFailed(MigrationExecutionContext<T> context, Exception oldError) {
        if (context.isDefaultOldFallback()) {
            throw new OldInvocationFailedException(oldError);
        }
        return executeFallback(context, oldError);
    }

    /**
     * 异步发送Diff请求；发生异常时仅打印日志。
     * 即使新旧接口调用失败，也会发送请求以记录调用详情。
     *
     * @param context           执行上下文
     * @param oldResult         旧接口调用结果
     * @param newResult         新接口调用结果
     * @param grayParam    用于发送的灰度参数
     * @param grayHit      是否命中灰度规则
     * @param fallbackTriggered 是否触发降级
     * @param <T>               返回值类型
     */
    protected <T> void sendDiffAsync(
            MigrationExecutionContext<T> context,
            InvocationResult<T> oldResult,
            InvocationResult<T> newResult,
            Map<String, Object> grayParam,
            boolean grayHit,
            boolean fallbackTriggered) {
        try {
            Object rawOld = oldResult.isSuccess() ? oldResult.value() : null;
            Object rawNew = newResult.isSuccess() ? newResult.value() : null;

            Object processedOld = rawOld;
            Object processedNew = rawNew;
            DiffPostProcessor postProcessor = context.getPostProcessor();
            if (postProcessor != null) {
                DiffPostProcessor.ProcessedResult processed = postProcessor
                        .process(context.getMigrationKey(), rawOld, rawNew);
                if (processed != null) {
                    processedOld = processed.processedOld();
                    processedNew = processed.processedNew();
                }
            }

            context.getDiffServiceCaller().executeDiffAsync(DiffRequest.builder()
                    .migrationKey(context.getMigrationKey())
                    .traceId(ThreadContext.getTraceId())
                    .oldJson(oldResult.isSuccess() ? JSON.toJSONString(processedOld) : null)
                    .newJson(newResult.isSuccess() ? JSON.toJSONString(processedNew) : null)
                    .oldCostTimeMs((int) oldResult.costTimeMs())
                    .newCostTimeMs((int) newResult.costTimeMs())
                    .grayParam(JSON.toJSONString(grayParam))
                    .oldSuccess(oldResult.isSuccess())
                    .newSuccess(newResult.isSuccess())
                    .oldErrorMessage(oldResult.error() != null ? oldResult.error().getMessage() : null)
                    .newErrorMessage(newResult.error() != null ? newResult.error().getMessage() : null)
                    .oldRequestParams(JSON.toJSONString(context.getArgs()))
                    .newRequestParams(JSON.toJSONString(context.getArgs()))
                    .migrationStatus(context.getMigrationTaskStatus())
                    .grayRules(JSON.toJSONString(context.getGrayRules()))
                    .grayHit(grayHit)
                    .fallbackTriggered(fallbackTriggered)
                    .build());
        } catch (Exception ex) {
            log.warn("send diff async failed, migrationKey={}", context.getMigrationKey(), ex);
        }
    }

    /**
     * 评估并匹配灰度规则。
     *
     * @param context        执行上下文
     * @param grayParam 提供的灰度参数
     * @return 如果命中规则，则返回true；否则返回false
     */
    protected boolean matchGray(MigrationExecutionContext<?> context, Map<String, Object> grayParam) {
        return context.getGrayMatcher().match(context.getGrayRules(), grayParam);
    }

    /**
     * 用于保存并发调用新旧接口产生的结果持有的记录类。
     *
     * @param oldResult 旧接口结果
     * @param newResult 新接口结果
     * @param <T>       返回值类型
     */
    protected record ConcurrentInvocationResult<T>(
            InvocationResult<T> oldResult,
            InvocationResult<T> newResult,
            CompletableFuture<InvocationResult<T>> oldResultFuture) {
    }

    /**
     * 标记异常已由降级逻辑抛出，防止外层 catch 重复调用 fallbackMethod。
     */
    public static final class FallbackExecutionException extends RuntimeException {
        public FallbackExecutionException(RuntimeException cause) {
            super(cause);
        }

        public RuntimeException unwrap() {
            return (RuntimeException) getCause();
        }
    }
}
