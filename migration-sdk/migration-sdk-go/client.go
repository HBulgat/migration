package migration

import (
	"fmt"
	"time"
)

type invocationResult struct {
	val    any
	err    error
	costMs int64
}

// Client 编排 7 阶段渐进式接口切流与异步 Diff 上报。
type Client struct {
	configClient     ConfigClient
	diffReporter     DiffReporter
	grayMatcher      GrayMatcher
	asyncWaitTimeout time.Duration
}

// NewClient 根据配置对象构造迁移客户端（自动启用配置缓存与异步 Diff 上报）。
func NewClient(cfg *Config) *Client {
	if cfg == nil {
		cfg = &Config{}
	}

	var cfgClient ConfigClient
	if cfg.ConfigCenterClient.Enable {
		timeout := time.Duration(cfg.ConfigCenterClient.TimeoutSeconds) * time.Second
		httpClient := NewHTTPConfigClient(
			cfg.ConfigCenterClient.Address,
			cfg.ConfigCenterClient.InternalToken,
			timeout,
		)
		if cfg.ConfigCenterClient.CacheEnable {
			refresh := time.Duration(cfg.ConfigCenterClient.CacheRefreshIntervalSeconds) * time.Second
			cfgClient = NewCachedConfigClient(httpClient, refresh)
		} else {
			cfgClient = httpClient
		}
	}

	reporter := NewAsyncDiffReporter(cfg.DiffReporter)
	waitTimeout := time.Duration(cfg.AsyncWaitTimeoutSeconds) * time.Second
	if waitTimeout <= 0 {
		waitTimeout = 5 * time.Second
	}

	return NewClientWithDeps(cfgClient, reporter, NewDefaultGrayMatcher(), waitTimeout)
}

// NewClientWithDeps 允许注入自定义 SPI 实现构造迁移客户端。
func NewClientWithDeps(cfgClient ConfigClient, reporter DiffReporter, matcher GrayMatcher, asyncWaitTimeout time.Duration) *Client {
	if matcher == nil {
		matcher = NewDefaultGrayMatcher()
	}
	if asyncWaitTimeout <= 0 {
		asyncWaitTimeout = 5 * time.Second
	}
	return &Client{
		configClient:     cfgClient,
		diffReporter:     reporter,
		grayMatcher:      matcher,
		asyncWaitTimeout: asyncWaitTimeout,
	}
}

// Close 释放底层配置刷新协程与异步 Diff 队列资源。
func (c *Client) Close() error {
	var firstErr error
	if c.configClient != nil {
		if err := c.configClient.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if c.diffReporter != nil {
		if err := c.diffReporter.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// Wrap 将新旧实现包装为受 7 阶段状态机控制的统一代理函数。
func (c *Client) Wrap(
	migrationKey string,
	paramHandler ParamHandler,
	postProcessor PostProcessor,
	oldFunc Function,
	newFunc Function,
	fallbackFunc Function,
) Function {
	return func(args ...interface{}) (interface{}, error) {
		status := StatusOld
		var grayRules []GrayRule

		if c.configClient != nil {
			if task, err := c.configClient.GetTask(migrationKey); err == nil && task != nil && task.Status >= StatusOld && task.Status <= StatusDecommissioningAll {
				status = task.Status
			}
			if status == StatusValidationGray || status == StatusGoLiveGray || status == StatusDecommissioningGray {
				if rules, err := c.configClient.GetGrayRules(migrationKey); err == nil {
					grayRules = rules
				}
			}
		}

		var grayParam map[string]any
		if paramHandler != nil {
			grayParam = paramHandler(args...)
		}
		if grayParam == nil {
			grayParam = map[string]any{}
		}

		switch status {
		case StatusOld:
			return c.invokeOldOnly(oldFunc, fallbackFunc, args)
		case StatusValidationGray:
			if c.grayMatcher.Match(grayRules, grayParam) {
				return c.invokeOldMainNewAsync(migrationKey, status, grayRules, grayParam, true, postProcessor, oldFunc, newFunc, fallbackFunc, args)
			}
			return c.invokeOldOnly(oldFunc, fallbackFunc, args)
		case StatusValidationAll:
			return c.invokeOldMainNewAsync(migrationKey, status, grayRules, grayParam, false, postProcessor, oldFunc, newFunc, fallbackFunc, args)
		case StatusGoLiveGray:
			if c.grayMatcher.Match(grayRules, grayParam) {
				return c.invokeNewOnly(oldFunc, newFunc, fallbackFunc, args)
			}
			return c.invokeOldMainNewAsync(migrationKey, status, grayRules, grayParam, false, postProcessor, oldFunc, newFunc, fallbackFunc, args)
		case StatusGoLiveAll:
			return c.invokeNewMainOldAsync(migrationKey, status, grayRules, grayParam, false, postProcessor, oldFunc, newFunc, fallbackFunc, args)
		case StatusDecommissioningGray:
			if c.grayMatcher.Match(grayRules, grayParam) {
				return c.invokeNewOnly(oldFunc, newFunc, fallbackFunc, args)
			}
			return c.invokeNewMainOldAsync(migrationKey, status, grayRules, grayParam, false, postProcessor, oldFunc, newFunc, fallbackFunc, args)
		case StatusDecommissioningAll:
			return c.invokeNewOnly(oldFunc, newFunc, fallbackFunc, args)
		default:
			return c.invokeOldOnly(oldFunc, fallbackFunc, args)
		}
	}
}

// invokeSafely 安全执行目标函数，捕获 panic 并记录执行耗时。
func invokeSafely(fn Function, args []any) (res invocationResult) {
	start := time.Now()
	defer func() {
		res.costMs = time.Since(start).Milliseconds()
		if r := recover(); r != nil {
			res.err = fmt.Errorf("panic recovered: %v", r)
		}
	}()
	if fn == nil {
		res.err = fmt.Errorf("migration target function is nil")
		return res
	}
	res.val, res.err = fn(args...)
	return res
}

func (c *Client) invokeOldOnly(oldFunc, fallbackFunc Function, args []any) (any, error) {
	res := invokeSafely(oldFunc, args)
	if res.err == nil {
		return res.val, nil
	}
	if fallbackFunc != nil {
		fb := invokeSafely(fallbackFunc, args)
		return fb.val, fb.err
	}
	return nil, res.err
}

func (c *Client) invokeNewOnly(oldFunc, newFunc, fallbackFunc Function, args []any) (any, error) {
	res := invokeSafely(newFunc, args)
	if res.err == nil {
		return res.val, nil
	}
	if fallbackFunc != nil {
		fb := invokeSafely(fallbackFunc, args)
		return fb.val, fb.err
	}
	fb := invokeSafely(oldFunc, args)
	return fb.val, fb.err
}

func (c *Client) invokeOldMainNewAsync(
	migrationKey string,
	status TaskStatus,
	grayRules []GrayRule,
	grayParam map[string]any,
	grayHit bool,
	postProcessor PostProcessor,
	oldFunc, newFunc, fallbackFunc Function,
	args []any,
) (any, error) {
	oldCh := make(chan invocationResult, 1)

	go func() {
		newRes := invokeSafely(newFunc, args)
		select {
		case oldRes := <-oldCh:
			c.sendDiff(migrationKey, status, grayRules, grayParam, grayHit, oldRes.err != nil, postProcessor, oldRes, newRes)
		case <-time.After(c.asyncWaitTimeout):
		}
	}()

	oldRes := invokeSafely(oldFunc, args)
	oldCh <- oldRes

	if oldRes.err == nil {
		return oldRes.val, nil
	}
	if fallbackFunc != nil {
		fb := invokeSafely(fallbackFunc, args)
		return fb.val, fb.err
	}
	return nil, oldRes.err
}

func (c *Client) invokeNewMainOldAsync(
	migrationKey string,
	status TaskStatus,
	grayRules []GrayRule,
	grayParam map[string]any,
	grayHit bool,
	postProcessor PostProcessor,
	oldFunc, newFunc, fallbackFunc Function,
	args []any,
) (any, error) {
	newCh := make(chan invocationResult, 1)
	oldCh := make(chan invocationResult, 1)

	go func() {
		oldRes := invokeSafely(oldFunc, args)
		oldCh <- oldRes
		select {
		case newRes := <-newCh:
			c.sendDiff(migrationKey, status, grayRules, grayParam, grayHit, newRes.err != nil, postProcessor, oldRes, newRes)
		case <-time.After(c.asyncWaitTimeout):
		}
	}()

	newRes := invokeSafely(newFunc, args)
	newCh <- newRes

	if newRes.err == nil {
		return newRes.val, nil
	}
	// 默认降级到旧接口时，直接复用已并发派发的异步旧调用结果避免重复执行。
	if fallbackFunc == nil {
		select {
		case oldRes := <-oldCh:
			return oldRes.val, oldRes.err
		case <-time.After(c.asyncWaitTimeout):
			fb := invokeSafely(oldFunc, args)
			return fb.val, fb.err
		}
	}
	fb := invokeSafely(fallbackFunc, args)
	return fb.val, fb.err
}
