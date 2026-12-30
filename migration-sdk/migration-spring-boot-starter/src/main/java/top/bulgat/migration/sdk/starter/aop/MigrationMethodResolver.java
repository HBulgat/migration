package top.bulgat.migration.sdk.starter.aop;

import java.lang.reflect.InvocationTargetException;
import java.lang.reflect.Method;
import java.util.Arrays;
import java.util.Collections;
import java.util.Objects;
import java.util.function.BiFunction;
import java.util.function.Function;
import org.springframework.aop.support.AopUtils;
import org.springframework.context.ApplicationContext;
import org.springframework.util.ClassUtils;
import org.springframework.util.ReflectionUtils;
import top.bulgat.migration.sdk.core.extension.DefaultDiffPostProcessor;
import top.bulgat.migration.sdk.core.extension.DiffPostProcessor;
import top.bulgat.migration.sdk.core.function.ParamHandler;

/**
 * 负责解析 @Migration 注解中的目标方法描述符、处理器 Bean 实例化及反射调用包装。
 */
final class MigrationMethodResolver {

    record ResolvedMethod(Object fixedTarget, Method method) {
    }

    /**
     * 将反射方法包装为单参调用函数。
     */
    Function<Object[], Object> invokeFunction(Object target, Method method) {
        return invocationArgs -> invoke(target, method, invocationArgs);
    }

    /**
     * 将降级方法包装为带异常参数的调用函数。
     */
    BiFunction<Object[], Exception, Object> invokeFallbackFunction(Object target, Method method, int entryParamCount) {
        return (invocationArgs, ex) -> {
            if (method.getParameterCount() == entryParamCount + 1) {
                Object[] finalArgs = new Object[invocationArgs.length + 1];
                System.arraycopy(invocationArgs, 0, finalArgs, 0, invocationArgs.length);
                finalArgs[finalArgs.length - 1] = ex;
                return invoke(target, method, finalArgs);
            }
            return invoke(target, method, invocationArgs);
        };
    }

    private Object invoke(Object target, Method method, Object[] args) {
        try {
            ReflectionUtils.makeAccessible(method);
            return method.invoke(target, args);
        } catch (InvocationTargetException ex) {
            Throwable targetException = ex.getTargetException();
            if (targetException instanceof RuntimeException runtimeException) {
                throw runtimeException;
            }
            throw new IllegalStateException(targetException);
        } catch (Exception ex) {
            throw new IllegalStateException(ex);
        }
    }

    /**
     * 解析方法描述符，支持格式：方法名、beanName#methodName 或 beanName.methodName。
     */
    ResolvedMethod resolveTargetMethod(
            ApplicationContext applicationContext,
            Object defaultTarget,
            String methodDescriptor,
            Class<?>[] entryTypes,
            boolean fallbackMethod) {
        String descriptor = methodDescriptor == null ? "" : methodDescriptor.trim();
        if (descriptor.isBlank()) {
            throw new IllegalStateException("method descriptor is blank");
        }

        int splitIndex = descriptor.indexOf('#');
        if (splitIndex < 0 && descriptor.contains(".")) {
            splitIndex = descriptor.lastIndexOf('.');
        }

        Class<?> actualTargetClass = AopUtils.getTargetClass(defaultTarget);
        if (splitIndex < 0) {
            Method method = resolveMethod(actualTargetClass, descriptor, entryTypes, fallbackMethod);
            ReflectionUtils.makeAccessible(method);
            return new ResolvedMethod(null, method);
        }

        if (splitIndex == 0 || splitIndex == descriptor.length() - 1) {
            throw new IllegalStateException("invalid method descriptor: " + methodDescriptor);
        }

        String beanName = descriptor.substring(0, splitIndex).trim();
        String methodName = descriptor.substring(splitIndex + 1).trim();
        if (beanName.isBlank() || methodName.isBlank()) {
            throw new IllegalStateException("invalid method descriptor: " + methodDescriptor);
        }
        if (applicationContext == null) {
            throw new IllegalStateException("applicationContext is not initialized");
        }

        Object bean;
        try {
            bean = applicationContext.getBean(beanName);
        } catch (Exception ex) {
            throw new IllegalStateException("bean not found: " + beanName, ex);
        }

        Class<?> beanClass = AopUtils.getTargetClass(bean);
        Method method = resolveMethod(beanClass, methodName, entryTypes, fallbackMethod);
        ReflectionUtils.makeAccessible(method);
        return new ResolvedMethod(bean, method);
    }

    private Method resolveMethod(
            Class<?> targetClass,
            String methodName,
            Class<?>[] entryTypes,
            boolean fallbackMethod) {
        Method[] methods = ReflectionUtils.getAllDeclaredMethods(targetClass);
        for (Method candidate : methods) {
            if (Objects.equals(candidate.getName(), methodName)
                    && candidate.getParameterCount() == entryTypes.length
                    && matchEntryParams(candidate.getParameterTypes(), entryTypes)) {
                return candidate;
            }
        }

        if (fallbackMethod) {
            for (Method candidate : methods) {
                if (Objects.equals(candidate.getName(), methodName)
                        && candidate.getParameterCount() == entryTypes.length + 1
                        && matchEntryParams(candidate.getParameterTypes(), entryTypes)
                        && Throwable.class.isAssignableFrom(candidate.getParameterTypes()[entryTypes.length])) {
                    return candidate;
                }
            }
        }

        throw new IllegalStateException(String.format(
                "method not found: %s with params %s in %s (fallbackMode=%b)",
                methodName, Arrays.toString(entryTypes), targetClass.getName(), fallbackMethod));
    }

    private boolean matchEntryParams(Class<?>[] candidateTypes, Class<?>[] entryTypes) {
        if (entryTypes.length > candidateTypes.length) {
            return false;
        }
        for (int i = 0; i < entryTypes.length; i++) {
            if (!ClassUtils.isAssignable(candidateTypes[i], entryTypes[i])) {
                return false;
            }
        }
        return true;
    }

    /**
     * 解析灰度参数处理器实例（优先从 Spring 容器获取，失败时反射构造）。
     */
    ParamHandler resolveParamHandler(ApplicationContext applicationContext, Class<? extends ParamHandler> handlerClass) {
        if (handlerClass == null || handlerClass == ParamHandler.class) {
            return args -> Collections.emptyMap();
        }
        if (applicationContext != null) {
            try {
                return applicationContext.getBean(handlerClass);
            } catch (Exception ignored) {
            }
        }
        try {
            return handlerClass.getDeclaredConstructor().newInstance();
        } catch (Exception ex) {
            throw new IllegalStateException("cannot create param handler: " + handlerClass.getName(), ex);
        }
    }

    /**
     * 解析 Diff 后置处理器实例（优先从 Spring 容器获取，失败时反射构造）。
     */
    DiffPostProcessor resolvePostProcessor(
            ApplicationContext applicationContext,
            Class<? extends DiffPostProcessor> processorClass) {
        if (processorClass == null || processorClass == DefaultDiffPostProcessor.class) {
            return new DefaultDiffPostProcessor();
        }
        if (applicationContext != null) {
            try {
                return applicationContext.getBean(processorClass);
            } catch (Exception ignored) {
            }
        }
        try {
            return processorClass.getDeclaredConstructor().newInstance();
        } catch (Exception ex) {
            throw new IllegalStateException("cannot create diff post processor: " + processorClass.getName(), ex);
        }
    }
}
