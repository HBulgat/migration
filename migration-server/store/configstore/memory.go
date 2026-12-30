package configstore

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/HBulgat/migration-server/model"
)

type MemoryStore struct {
	mu             sync.RWMutex
	tasks          map[string]*model.MigrationTask
	grayRules      map[string]map[string]*model.GrayRule
	diffRules      map[string]map[string]*model.DiffRule
	alertRules     map[string]map[string]*model.AlertRule
	alertTemplates map[string]*model.AlertTemplate
	sdkTokens      map[string]*model.SDKToken
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tasks:          make(map[string]*model.MigrationTask),
		grayRules:      make(map[string]map[string]*model.GrayRule),
		diffRules:      make(map[string]map[string]*model.DiffRule),
		alertRules:     make(map[string]map[string]*model.AlertRule),
		alertTemplates: make(map[string]*model.AlertTemplate),
		sdkTokens:      make(map[string]*model.SDKToken),
	}
}

func (m *MemoryStore) CreateTask(_ context.Context, task *model.MigrationTask) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.tasks[task.MigrationKey]; exists {
		return model.ErrAlreadyExists
	}
	now := time.Now()
	cp := *task
	if cp.CreateTime.IsZero() {
		cp.CreateTime = now
	}
	if cp.UpdateTime.IsZero() {
		cp.UpdateTime = now
	}
	m.tasks[cp.MigrationKey] = &cp
	return nil
}

func (m *MemoryStore) UpdateTask(_ context.Context, task *model.MigrationTask) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	existing, exists := m.tasks[task.MigrationKey]
	if !exists {
		return model.ErrNotFound
	}
	cp := *task
	cp.CreateTime = existing.CreateTime
	cp.UpdateTime = time.Now()
	m.tasks[cp.MigrationKey] = &cp
	return nil
}

func (m *MemoryStore) GetTask(_ context.Context, migrationKey string) (*model.MigrationTask, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	t, exists := m.tasks[migrationKey]
	if !exists {
		return nil, model.ErrNotFound
	}
	cp := *t
	return &cp, nil
}

func (m *MemoryStore) ListTasks(_ context.Context) ([]*model.MigrationTask, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	res := make([]*model.MigrationTask, 0, len(m.tasks))
	for _, t := range m.tasks {
		cp := *t
		res = append(res, &cp)
	}
	sort.Slice(res, func(i, j int) bool {
		return res[i].MigrationKey < res[j].MigrationKey
	})
	return res, nil
}

func (m *MemoryStore) DeleteTask(_ context.Context, migrationKey string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.tasks[migrationKey]; !exists {
		return model.ErrNotFound
	}
	delete(m.tasks, migrationKey)
	return nil
}

// --- 灰度规则 ---

func (m *MemoryStore) CreateGrayRule(_ context.Context, rule *model.GrayRule) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	bucket := m.grayRules[rule.MigrationKey]
	if bucket == nil {
		bucket = make(map[string]*model.GrayRule)
		m.grayRules[rule.MigrationKey] = bucket
	}
	if _, exists := bucket[rule.RuleID]; exists {
		return model.ErrAlreadyExists
	}
	now := time.Now()
	cp := *rule
	if cp.CreateTime.IsZero() {
		cp.CreateTime = now
	}
	if cp.UpdateTime.IsZero() {
		cp.UpdateTime = now
	}
	bucket[cp.RuleID] = &cp
	return nil
}

func (m *MemoryStore) UpdateGrayRule(_ context.Context, rule *model.GrayRule) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	bucket := m.grayRules[rule.MigrationKey]
	existing, exists := bucket[rule.RuleID]
	if !exists {
		return model.ErrNotFound
	}
	cp := *rule
	cp.CreateTime = existing.CreateTime
	cp.UpdateTime = time.Now()
	bucket[cp.RuleID] = &cp
	return nil
}

func (m *MemoryStore) ListGrayRules(_ context.Context, migrationKey string) ([]*model.GrayRule, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	bucket := m.grayRules[migrationKey]
	res := make([]*model.GrayRule, 0, len(bucket))
	for _, r := range bucket {
		cp := *r
		res = append(res, &cp)
	}
	sort.Slice(res, func(i, j int) bool { return res[i].RuleID < res[j].RuleID })
	return res, nil
}

func (m *MemoryStore) DeleteGrayRule(_ context.Context, migrationKey, ruleID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	bucket := m.grayRules[migrationKey]
	if _, exists := bucket[ruleID]; !exists {
		return model.ErrNotFound
	}
	delete(bucket, ruleID)
	return nil
}

// --- Diff 规则 ---

func (m *MemoryStore) CreateDiffRule(_ context.Context, rule *model.DiffRule) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	bucket := m.diffRules[rule.MigrationKey]
	if bucket == nil {
		bucket = make(map[string]*model.DiffRule)
		m.diffRules[rule.MigrationKey] = bucket
	}
	if _, exists := bucket[rule.RuleID]; exists {
		return model.ErrAlreadyExists
	}
	now := time.Now()
	cp := *rule
	if cp.CreateTime.IsZero() {
		cp.CreateTime = now
	}
	if cp.UpdateTime.IsZero() {
		cp.UpdateTime = now
	}
	bucket[cp.RuleID] = &cp
	return nil
}

func (m *MemoryStore) UpdateDiffRule(_ context.Context, rule *model.DiffRule) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	bucket := m.diffRules[rule.MigrationKey]
	existing, exists := bucket[rule.RuleID]
	if !exists {
		return model.ErrNotFound
	}
	cp := *rule
	cp.CreateTime = existing.CreateTime
	cp.UpdateTime = time.Now()
	bucket[cp.RuleID] = &cp
	return nil
}

func (m *MemoryStore) ListDiffRules(_ context.Context, migrationKey string) ([]*model.DiffRule, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	bucket := m.diffRules[migrationKey]
	res := make([]*model.DiffRule, 0, len(bucket))
	for _, r := range bucket {
		cp := *r
		res = append(res, &cp)
	}
	sort.Slice(res, func(i, j int) bool {
		if res[i].Weight != res[j].Weight {
			return res[i].Weight > res[j].Weight
		}
		return res[i].RuleID < res[j].RuleID
	})
	return res, nil
}

func (m *MemoryStore) DeleteDiffRule(_ context.Context, migrationKey, ruleID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	bucket := m.diffRules[migrationKey]
	if _, exists := bucket[ruleID]; !exists {
		return model.ErrNotFound
	}
	delete(bucket, ruleID)
	return nil
}

// --- 告警规则 ---

func (m *MemoryStore) CreateAlertRule(_ context.Context, rule *model.AlertRule) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	bucket := m.alertRules[rule.MigrationKey]
	if bucket == nil {
		bucket = make(map[string]*model.AlertRule)
		m.alertRules[rule.MigrationKey] = bucket
	}
	if _, exists := bucket[rule.RuleID]; exists {
		return model.ErrAlreadyExists
	}
	now := time.Now()
	cp := cloneAlertRule(rule)
	if cp.CreateTime.IsZero() {
		cp.CreateTime = now
	}
	if cp.UpdateTime.IsZero() {
		cp.UpdateTime = now
	}
	bucket[cp.RuleID] = cp
	return nil
}

func (m *MemoryStore) UpdateAlertRule(_ context.Context, rule *model.AlertRule) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	bucket := m.alertRules[rule.MigrationKey]
	existing, exists := bucket[rule.RuleID]
	if !exists {
		return model.ErrNotFound
	}
	cp := cloneAlertRule(rule)
	cp.CreateTime = existing.CreateTime
	cp.UpdateTime = time.Now()
	bucket[cp.RuleID] = cp
	return nil
}

func (m *MemoryStore) ListAlertRules(_ context.Context, migrationKey string) ([]*model.AlertRule, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	bucket := m.alertRules[migrationKey]
	res := make([]*model.AlertRule, 0, len(bucket))
	for _, r := range bucket {
		res = append(res, cloneAlertRule(r))
	}
	sort.Slice(res, func(i, j int) bool { return res[i].RuleID < res[j].RuleID })
	return res, nil
}

func (m *MemoryStore) DeleteAlertRule(_ context.Context, migrationKey, ruleID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	bucket := m.alertRules[migrationKey]
	if _, exists := bucket[ruleID]; !exists {
		return model.ErrNotFound
	}
	delete(bucket, ruleID)
	return nil
}

// --- 告警模板 ---

func (m *MemoryStore) CreateAlertTemplate(_ context.Context, tpl *model.AlertTemplate) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.alertTemplates[tpl.TemplateKey]; exists {
		return model.ErrAlreadyExists
	}
	now := time.Now()
	cp := *tpl
	if cp.CreateTime.IsZero() {
		cp.CreateTime = now
	}
	if cp.UpdateTime.IsZero() {
		cp.UpdateTime = now
	}
	m.alertTemplates[cp.TemplateKey] = &cp
	return nil
}

func (m *MemoryStore) UpdateAlertTemplate(_ context.Context, tpl *model.AlertTemplate) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	existing, exists := m.alertTemplates[tpl.TemplateKey]
	if !exists {
		return model.ErrNotFound
	}
	cp := *tpl
	cp.CreateTime = existing.CreateTime
	cp.UpdateTime = time.Now()
	m.alertTemplates[cp.TemplateKey] = &cp
	return nil
}

func (m *MemoryStore) GetAlertTemplate(_ context.Context, templateKey string) (*model.AlertTemplate, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	tpl, exists := m.alertTemplates[templateKey]
	if !exists {
		return nil, model.ErrNotFound
	}
	cp := *tpl
	return &cp, nil
}

func (m *MemoryStore) ListAlertTemplates(_ context.Context) ([]*model.AlertTemplate, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	res := make([]*model.AlertTemplate, 0, len(m.alertTemplates))
	for _, tpl := range m.alertTemplates {
		cp := *tpl
		res = append(res, &cp)
	}
	sort.Slice(res, func(i, j int) bool { return res[i].TemplateKey < res[j].TemplateKey })
	return res, nil
}

func cloneAlertRule(r *model.AlertRule) *model.AlertRule {
	cp := *r
	if r.Receivers != nil {
		cp.Receivers = append([]string(nil), r.Receivers...)
	} else {
		cp.Receivers = []string{}
	}
	return &cp
}

// --- SDKToken ---

func cloneSDKToken(t *model.SDKToken) *model.SDKToken {
	cp := *t
	if t.ExpiresAt != nil {
		exp := *t.ExpiresAt
		cp.ExpiresAt = &exp
	}
	return &cp
}

func (m *MemoryStore) CreateSDKToken(_ context.Context, tok *model.SDKToken) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.sdkTokens[tok.TokenID]; exists {
		return model.ErrAlreadyExists
	}
	for _, existing := range m.sdkTokens {
		if existing.TokenHash == tok.TokenHash {
			return model.ErrAlreadyExists
		}
	}
	now := time.Now()
	cp := cloneSDKToken(tok)
	if cp.CreateTime.IsZero() {
		cp.CreateTime = now
	}
	if cp.UpdateTime.IsZero() {
		cp.UpdateTime = now
	}
	m.sdkTokens[cp.TokenID] = cp
	tok.CreateTime = cp.CreateTime
	tok.UpdateTime = cp.UpdateTime
	return nil
}

func (m *MemoryStore) GetSDKTokenByHash(_ context.Context, tokenHash string) (*model.SDKToken, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, tok := range m.sdkTokens {
		if tok.TokenHash == tokenHash {
			return cloneSDKToken(tok), nil
		}
	}
	return nil, model.ErrNotFound
}

func (m *MemoryStore) ListSDKTokens(_ context.Context) ([]*model.SDKToken, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	res := make([]*model.SDKToken, 0, len(m.sdkTokens))
	for _, tok := range m.sdkTokens {
		res = append(res, cloneSDKToken(tok))
	}
	sort.Slice(res, func(i, j int) bool { return res[i].CreateTime.After(res[j].CreateTime) })
	return res, nil
}

func (m *MemoryStore) UpdateSDKTokenEnable(_ context.Context, tokenID string, enable bool) (*model.SDKToken, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	tok, ok := m.sdkTokens[tokenID]
	if !ok {
		return nil, model.ErrNotFound
	}
	tok.Enable = enable
	tok.UpdateTime = time.Now()
	return cloneSDKToken(tok), nil
}

func (m *MemoryStore) DeleteSDKToken(_ context.Context, tokenID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.sdkTokens[tokenID]; !ok {
		return model.ErrNotFound
	}
	delete(m.sdkTokens, tokenID)
	return nil
}
