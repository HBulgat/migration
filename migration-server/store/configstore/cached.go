package configstore

import (
	"context"
	"sync"
	"time"

	"github.com/HBulgat/migration-server/model"
)

type cacheEntry[T any] struct {
	value     T
	expiresAt time.Time
}

func (e cacheEntry[T]) valid(now time.Time) bool {
	return now.Before(e.expiresAt)
}

// CachedStore 为 Store 包装线程安全的进程内 TTL 缓存，加速 SDK 与 Diff 高频读取。
type CachedStore struct {
	delegate Store
	ttl      time.Duration

	mu              sync.RWMutex
	tasks           map[string]cacheEntry[*model.MigrationTask]
	grayRules       map[string]cacheEntry[[]*model.GrayRule]
	diffRules       map[string]cacheEntry[[]*model.DiffRule]
	alertRules      map[string]cacheEntry[[]*model.AlertRule]
	alertTemplates  map[string]cacheEntry[*model.AlertTemplate]
	sdkTokensByHash map[string]cacheEntry[*model.SDKToken]
}

func NewCachedStore(delegate Store, ttl time.Duration) *CachedStore {
	if ttl <= 0 {
		ttl = 10 * time.Second
	}
	return &CachedStore{
		delegate:        delegate,
		ttl:             ttl,
		tasks:           make(map[string]cacheEntry[*model.MigrationTask]),
		grayRules:       make(map[string]cacheEntry[[]*model.GrayRule]),
		diffRules:       make(map[string]cacheEntry[[]*model.DiffRule]),
		alertRules:      make(map[string]cacheEntry[[]*model.AlertRule]),
		alertTemplates:  make(map[string]cacheEntry[*model.AlertTemplate]),
		sdkTokensByHash: make(map[string]cacheEntry[*model.SDKToken]),
	}
}

func (c *CachedStore) CreateTask(ctx context.Context, task *model.MigrationTask) error {
	if err := c.delegate.CreateTask(ctx, task); err != nil {
		return err
	}
	c.mu.Lock()
	delete(c.tasks, task.MigrationKey)
	c.mu.Unlock()
	return nil
}

func (c *CachedStore) UpdateTask(ctx context.Context, task *model.MigrationTask) error {
	if err := c.delegate.UpdateTask(ctx, task); err != nil {
		return err
	}
	c.mu.Lock()
	delete(c.tasks, task.MigrationKey)
	c.mu.Unlock()
	return nil
}

func (c *CachedStore) GetTask(ctx context.Context, migrationKey string) (*model.MigrationTask, error) {
	now := time.Now()
	c.mu.RLock()
	if entry, ok := c.tasks[migrationKey]; ok && entry.valid(now) {
		cp := *entry.value
		c.mu.RUnlock()
		return &cp, nil
	}
	c.mu.RUnlock()

	task, err := c.delegate.GetTask(ctx, migrationKey)
	if err != nil {
		return nil, err
	}
	cp := *task
	c.mu.Lock()
	c.tasks[migrationKey] = cacheEntry[*model.MigrationTask]{value: &cp, expiresAt: time.Now().Add(c.ttl)}
	c.mu.Unlock()
	ret := *task
	return &ret, nil
}

func (c *CachedStore) ListTasks(ctx context.Context) ([]*model.MigrationTask, error) {
	return c.delegate.ListTasks(ctx)
}

func (c *CachedStore) DeleteTask(ctx context.Context, migrationKey string) error {
	if err := c.delegate.DeleteTask(ctx, migrationKey); err != nil {
		return err
	}
	c.mu.Lock()
	delete(c.tasks, migrationKey)
	c.mu.Unlock()
	return nil
}

func (c *CachedStore) CreateGrayRule(ctx context.Context, rule *model.GrayRule) error {
	if err := c.delegate.CreateGrayRule(ctx, rule); err != nil {
		return err
	}
	c.mu.Lock()
	delete(c.grayRules, rule.MigrationKey)
	c.mu.Unlock()
	return nil
}

func (c *CachedStore) UpdateGrayRule(ctx context.Context, rule *model.GrayRule) error {
	if err := c.delegate.UpdateGrayRule(ctx, rule); err != nil {
		return err
	}
	c.mu.Lock()
	delete(c.grayRules, rule.MigrationKey)
	c.mu.Unlock()
	return nil
}

func (c *CachedStore) ListGrayRules(ctx context.Context, migrationKey string) ([]*model.GrayRule, error) {
	now := time.Now()
	c.mu.RLock()
	if entry, ok := c.grayRules[migrationKey]; ok && entry.valid(now) {
		res := cloneGrayRules(entry.value)
		c.mu.RUnlock()
		return res, nil
	}
	c.mu.RUnlock()

	rules, err := c.delegate.ListGrayRules(ctx, migrationKey)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.grayRules[migrationKey] = cacheEntry[[]*model.GrayRule]{
		value:     cloneGrayRules(rules),
		expiresAt: time.Now().Add(c.ttl),
	}
	c.mu.Unlock()
	return cloneGrayRules(rules), nil
}

func (c *CachedStore) DeleteGrayRule(ctx context.Context, migrationKey, ruleID string) error {
	if err := c.delegate.DeleteGrayRule(ctx, migrationKey, ruleID); err != nil {
		return err
	}
	c.mu.Lock()
	delete(c.grayRules, migrationKey)
	c.mu.Unlock()
	return nil
}

func (c *CachedStore) CreateDiffRule(ctx context.Context, rule *model.DiffRule) error {
	if err := c.delegate.CreateDiffRule(ctx, rule); err != nil {
		return err
	}
	c.mu.Lock()
	delete(c.diffRules, rule.MigrationKey)
	c.mu.Unlock()
	return nil
}

func (c *CachedStore) UpdateDiffRule(ctx context.Context, rule *model.DiffRule) error {
	if err := c.delegate.UpdateDiffRule(ctx, rule); err != nil {
		return err
	}
	c.mu.Lock()
	delete(c.diffRules, rule.MigrationKey)
	c.mu.Unlock()
	return nil
}

func (c *CachedStore) ListDiffRules(ctx context.Context, migrationKey string) ([]*model.DiffRule, error) {
	now := time.Now()
	c.mu.RLock()
	if entry, ok := c.diffRules[migrationKey]; ok && entry.valid(now) {
		res := cloneDiffRules(entry.value)
		c.mu.RUnlock()
		return res, nil
	}
	c.mu.RUnlock()

	rules, err := c.delegate.ListDiffRules(ctx, migrationKey)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.diffRules[migrationKey] = cacheEntry[[]*model.DiffRule]{
		value:     cloneDiffRules(rules),
		expiresAt: time.Now().Add(c.ttl),
	}
	c.mu.Unlock()
	return cloneDiffRules(rules), nil
}

func (c *CachedStore) DeleteDiffRule(ctx context.Context, migrationKey, ruleID string) error {
	if err := c.delegate.DeleteDiffRule(ctx, migrationKey, ruleID); err != nil {
		return err
	}
	c.mu.Lock()
	delete(c.diffRules, migrationKey)
	c.mu.Unlock()
	return nil
}

func (c *CachedStore) CreateAlertRule(ctx context.Context, rule *model.AlertRule) error {
	if err := c.delegate.CreateAlertRule(ctx, rule); err != nil {
		return err
	}
	c.mu.Lock()
	delete(c.alertRules, rule.MigrationKey)
	c.mu.Unlock()
	return nil
}

func (c *CachedStore) UpdateAlertRule(ctx context.Context, rule *model.AlertRule) error {
	if err := c.delegate.UpdateAlertRule(ctx, rule); err != nil {
		return err
	}
	c.mu.Lock()
	delete(c.alertRules, rule.MigrationKey)
	c.mu.Unlock()
	return nil
}

func (c *CachedStore) ListAlertRules(ctx context.Context, migrationKey string) ([]*model.AlertRule, error) {
	now := time.Now()
	c.mu.RLock()
	if entry, ok := c.alertRules[migrationKey]; ok && entry.valid(now) {
		res := cloneAlertRules(entry.value)
		c.mu.RUnlock()
		return res, nil
	}
	c.mu.RUnlock()

	rules, err := c.delegate.ListAlertRules(ctx, migrationKey)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.alertRules[migrationKey] = cacheEntry[[]*model.AlertRule]{
		value:     cloneAlertRules(rules),
		expiresAt: time.Now().Add(c.ttl),
	}
	c.mu.Unlock()
	return cloneAlertRules(rules), nil
}

func (c *CachedStore) DeleteAlertRule(ctx context.Context, migrationKey, ruleID string) error {
	if err := c.delegate.DeleteAlertRule(ctx, migrationKey, ruleID); err != nil {
		return err
	}
	c.mu.Lock()
	delete(c.alertRules, migrationKey)
	c.mu.Unlock()
	return nil
}

func (c *CachedStore) CreateAlertTemplate(ctx context.Context, tpl *model.AlertTemplate) error {
	if err := c.delegate.CreateAlertTemplate(ctx, tpl); err != nil {
		return err
	}
	c.mu.Lock()
	delete(c.alertTemplates, tpl.TemplateKey)
	c.mu.Unlock()
	return nil
}

func (c *CachedStore) UpdateAlertTemplate(ctx context.Context, tpl *model.AlertTemplate) error {
	if err := c.delegate.UpdateAlertTemplate(ctx, tpl); err != nil {
		return err
	}
	c.mu.Lock()
	delete(c.alertTemplates, tpl.TemplateKey)
	c.mu.Unlock()
	return nil
}

func (c *CachedStore) GetAlertTemplate(ctx context.Context, templateKey string) (*model.AlertTemplate, error) {
	now := time.Now()
	c.mu.RLock()
	if entry, ok := c.alertTemplates[templateKey]; ok && entry.valid(now) {
		cp := *entry.value
		c.mu.RUnlock()
		return &cp, nil
	}
	c.mu.RUnlock()

	tpl, err := c.delegate.GetAlertTemplate(ctx, templateKey)
	if err != nil {
		return nil, err
	}
	cp := *tpl
	c.mu.Lock()
	c.alertTemplates[templateKey] = cacheEntry[*model.AlertTemplate]{value: &cp, expiresAt: time.Now().Add(c.ttl)}
	c.mu.Unlock()
	ret := *tpl
	return &ret, nil
}

func (c *CachedStore) ListAlertTemplates(ctx context.Context) ([]*model.AlertTemplate, error) {
	return c.delegate.ListAlertTemplates(ctx)
}

func (c *CachedStore) CreateSDKToken(ctx context.Context, tok *model.SDKToken) error {
	if err := c.delegate.CreateSDKToken(ctx, tok); err != nil {
		return err
	}
	c.mu.Lock()
	delete(c.sdkTokensByHash, tok.TokenHash)
	c.mu.Unlock()
	return nil
}

func (c *CachedStore) GetSDKTokenByHash(ctx context.Context, tokenHash string) (*model.SDKToken, error) {
	now := time.Now()
	c.mu.RLock()
	if entry, ok := c.sdkTokensByHash[tokenHash]; ok && entry.valid(now) {
		cp := cloneSDKToken(entry.value)
		c.mu.RUnlock()
		return cp, nil
	}
	c.mu.RUnlock()

	tok, err := c.delegate.GetSDKTokenByHash(ctx, tokenHash)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.sdkTokensByHash[tokenHash] = cacheEntry[*model.SDKToken]{
		value:     cloneSDKToken(tok),
		expiresAt: time.Now().Add(c.ttl),
	}
	c.mu.Unlock()
	return cloneSDKToken(tok), nil
}

func (c *CachedStore) ListSDKTokens(ctx context.Context) ([]*model.SDKToken, error) {
	return c.delegate.ListSDKTokens(ctx)
}

func (c *CachedStore) UpdateSDKTokenEnable(ctx context.Context, tokenID string, enable bool) (*model.SDKToken, error) {
	tok, err := c.delegate.UpdateSDKTokenEnable(ctx, tokenID, enable)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.sdkTokensByHash = make(map[string]cacheEntry[*model.SDKToken])
	c.mu.Unlock()
	return tok, nil
}

func (c *CachedStore) DeleteSDKToken(ctx context.Context, tokenID string) error {
	if err := c.delegate.DeleteSDKToken(ctx, tokenID); err != nil {
		return err
	}
	c.mu.Lock()
	c.sdkTokensByHash = make(map[string]cacheEntry[*model.SDKToken])
	c.mu.Unlock()
	return nil
}

func cloneGrayRules(src []*model.GrayRule) []*model.GrayRule {
	res := make([]*model.GrayRule, 0, len(src))
	for _, r := range src {
		cp := *r
		res = append(res, &cp)
	}
	return res
}

func cloneDiffRules(src []*model.DiffRule) []*model.DiffRule {
	res := make([]*model.DiffRule, 0, len(src))
	for _, r := range src {
		cp := *r
		res = append(res, &cp)
	}
	return res
}

func cloneAlertRules(src []*model.AlertRule) []*model.AlertRule {
	res := make([]*model.AlertRule, 0, len(src))
	for _, r := range src {
		res = append(res, cloneAlertRule(r))
	}
	return res
}
