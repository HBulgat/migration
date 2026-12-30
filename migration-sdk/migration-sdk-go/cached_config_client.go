package migration

import (
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

// CachedConfigClient 为 ConfigClient 包装 singleflight 懒加载、失败退避与后台定时刷新缓存。
type CachedConfigClient struct {
	delegate ConfigClient

	mu           sync.RWMutex
	tasks        map[string]*MigrationTask
	rules        map[string][]GrayRule
	taskFailedAt map[string]time.Time
	ruleFailedAt map[string]time.Time
	trackedKeys  map[string]struct{}

	sf     singleflight.Group
	stopCh chan struct{}
	wg     sync.WaitGroup
	once   sync.Once
}

// NewCachedConfigClient 创建带后台定期刷新的配置缓存客户端。
func NewCachedConfigClient(delegate ConfigClient, refreshInterval time.Duration) *CachedConfigClient {
	if refreshInterval <= 0 {
		refreshInterval = 60 * time.Second
	}
	c := &CachedConfigClient{
		delegate:     delegate,
		tasks:        make(map[string]*MigrationTask),
		rules:        make(map[string][]GrayRule),
		taskFailedAt: make(map[string]time.Time),
		ruleFailedAt: make(map[string]time.Time),
		trackedKeys:  make(map[string]struct{}),
		stopCh:       make(chan struct{}),
	}
	c.wg.Add(1)
	go c.refreshLoop(refreshInterval)
	return c
}

// GetTask 优先命中本地缓存，未命中时使用 singleflight 合并回源并在失败时触发退避。
func (c *CachedConfigClient) GetTask(migrationKey string) (*MigrationTask, error) {
	c.trackKey(migrationKey)

	c.mu.RLock()
	if cached, ok := c.tasks[migrationKey]; ok {
		cp := *cached
		c.mu.RUnlock()
		return &cp, nil
	}
	if failedAt, ok := c.taskFailedAt[migrationKey]; ok && time.Since(failedAt) < defaultFailureBackoff {
		c.mu.RUnlock()
		return nil, fmt.Errorf("task fetch in backoff for %s", migrationKey)
	}
	c.mu.RUnlock()

	val, err, _ := c.sf.Do("task:"+migrationKey, func() (any, error) {
		task, err := c.delegate.GetTask(migrationKey)
		if err != nil {
			c.mu.Lock()
			c.taskFailedAt[migrationKey] = time.Now()
			c.mu.Unlock()
			return nil, err
		}
		cp := *task
		c.mu.Lock()
		c.tasks[migrationKey] = &cp
		delete(c.taskFailedAt, migrationKey)
		c.mu.Unlock()
		return &cp, nil
	})
	if err != nil {
		return nil, err
	}
	cp := *(val.(*MigrationTask))
	return &cp, nil
}

// GetGrayRules 优先命中本地缓存，未命中时合并回源查询灰度规则列表。
func (c *CachedConfigClient) GetGrayRules(migrationKey string) ([]GrayRule, error) {
	c.trackKey(migrationKey)

	c.mu.RLock()
	if cached, ok := c.rules[migrationKey]; ok {
		cp := append([]GrayRule(nil), cached...)
		c.mu.RUnlock()
		return cp, nil
	}
	if failedAt, ok := c.ruleFailedAt[migrationKey]; ok && time.Since(failedAt) < defaultFailureBackoff {
		c.mu.RUnlock()
		return []GrayRule{}, nil
	}
	c.mu.RUnlock()

	val, err, _ := c.sf.Do("gray:"+migrationKey, func() (any, error) {
		rules, err := c.delegate.GetGrayRules(migrationKey)
		if err != nil {
			c.mu.Lock()
			c.ruleFailedAt[migrationKey] = time.Now()
			c.mu.Unlock()
			return []GrayRule{}, err
		}
		cp := append([]GrayRule(nil), rules...)
		c.mu.Lock()
		c.rules[migrationKey] = cp
		delete(c.ruleFailedAt, migrationKey)
		c.mu.Unlock()
		return cp, nil
	})
	if err != nil {
		return []GrayRule{}, err
	}
	return append([]GrayRule(nil), val.([]GrayRule)...), nil
}

func (c *CachedConfigClient) trackKey(key string) {
	c.mu.RLock()
	_, ok := c.trackedKeys[key]
	c.mu.RUnlock()
	if ok {
		return
	}
	c.mu.Lock()
	c.trackedKeys[key] = struct{}{}
	c.mu.Unlock()
}

func (c *CachedConfigClient) refreshLoop(interval time.Duration) {
	defer c.wg.Done()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-c.stopCh:
			return
		case <-ticker.C:
			c.refreshAll()
		}
	}
}

func (c *CachedConfigClient) refreshAll() {
	c.mu.RLock()
	keys := make([]string, 0, len(c.trackedKeys))
	for k := range c.trackedKeys {
		keys = append(keys, k)
	}
	c.mu.RUnlock()

	for _, key := range keys {
		if task, err := c.delegate.GetTask(key); err == nil && task != nil {
			cp := *task
			c.mu.Lock()
			c.tasks[key] = &cp
			delete(c.taskFailedAt, key)
			c.mu.Unlock()
		}
		if rules, err := c.delegate.GetGrayRules(key); err == nil {
			cp := append([]GrayRule(nil), rules...)
			c.mu.Lock()
			c.rules[key] = cp
			delete(c.ruleFailedAt, key)
			c.mu.Unlock()
		}
	}
}

// Close 停止后台刷新协程并关闭底层配置客户端。
func (c *CachedConfigClient) Close() error {
	c.once.Do(func() {
		close(c.stopCh)
		c.wg.Wait()
	})
	return c.delegate.Close()
}
