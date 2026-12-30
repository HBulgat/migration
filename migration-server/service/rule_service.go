package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/utils"
)

// CELValidator 定义 SCRIPT 类型 Diff 规则的 CEL 表达式校验边界，解耦对 diff.Engine 具体类型的依赖。
type CELValidator interface {
	ValidateCEL(expr string) error
}

// RuleStore 定义灰度规则与 Diff 规则所需的最小存储接口。
type RuleStore interface {
	CreateGrayRule(ctx context.Context, rule *model.GrayRule) error
	UpdateGrayRule(ctx context.Context, rule *model.GrayRule) error
	ListGrayRules(ctx context.Context, migrationKey string) ([]*model.GrayRule, error)
	DeleteGrayRule(ctx context.Context, migrationKey, ruleID string) error

	CreateDiffRule(ctx context.Context, rule *model.DiffRule) error
	UpdateDiffRule(ctx context.Context, rule *model.DiffRule) error
	ListDiffRules(ctx context.Context, migrationKey string) ([]*model.DiffRule, error)
	DeleteDiffRule(ctx context.Context, migrationKey, ruleID string) error
}

// RuleService 封装灰度规则与 Diff 规则的校验、ID 生成与启停切换用例。
type RuleService struct {
	store        RuleStore
	celValidator CELValidator
}

// NewRuleService 创建规则管理应用服务。
func NewRuleService(store RuleStore, celValidator CELValidator) *RuleService {
	return &RuleService{store: store, celValidator: celValidator}
}

// ListGrayRules 查询指定任务的灰度规则列表。
func (s *RuleService) ListGrayRules(ctx context.Context, migrationKey string) ([]*model.GrayRule, error) {
	return s.store.ListGrayRules(ctx, migrationKey)
}

// CreateGrayRule 校验并创建灰度规则，缺失 RuleID 时自动生成。
func (s *RuleService) CreateGrayRule(ctx context.Context, rule *model.GrayRule) (*model.GrayRule, error) {
	if rule == nil || strings.TrimSpace(rule.MigrationKey) == "" || rule.RuleType == "" {
		return nil, fmt.Errorf("%w: migration_key and rule_type are required", model.ErrInvalidParam)
	}
	if rule.RuleID == "" {
		rule.RuleID = utils.NewID("gr")
	}
	if err := s.store.CreateGrayRule(ctx, rule); err != nil {
		return nil, err
	}
	return rule, nil
}

// UpdateGrayRule 校验并更新灰度规则。
func (s *RuleService) UpdateGrayRule(ctx context.Context, rule *model.GrayRule) (*model.GrayRule, error) {
	if rule == nil || strings.TrimSpace(rule.MigrationKey) == "" || strings.TrimSpace(rule.RuleID) == "" {
		return nil, fmt.Errorf("%w: migration_key and rule_id are required", model.ErrInvalidParam)
	}
	if err := s.store.UpdateGrayRule(ctx, rule); err != nil {
		return nil, err
	}
	return rule, nil
}

// UpdateGrayRuleEnable 切换指定灰度规则的启用状态。
func (s *RuleService) UpdateGrayRuleEnable(ctx context.Context, migrationKey, ruleID string, enable bool) (*model.GrayRule, error) {
	if strings.TrimSpace(migrationKey) == "" || strings.TrimSpace(ruleID) == "" {
		return nil, fmt.Errorf("%w: migration_key and rule_id are required", model.ErrInvalidParam)
	}
	rules, err := s.store.ListGrayRules(ctx, migrationKey)
	if err != nil {
		return nil, err
	}
	for _, r := range rules {
		if r.RuleID == ruleID {
			r.Enable = enable
			if err := s.store.UpdateGrayRule(ctx, r); err != nil {
				return nil, err
			}
			return r, nil
		}
	}
	return nil, fmt.Errorf("%w: gray rule %s", model.ErrNotFound, ruleID)
}

// DeleteGrayRule 删除指定灰度规则。
func (s *RuleService) DeleteGrayRule(ctx context.Context, migrationKey, ruleID string) error {
	if strings.TrimSpace(migrationKey) == "" || strings.TrimSpace(ruleID) == "" {
		return fmt.Errorf("%w: migration_key and rule_id are required", model.ErrInvalidParam)
	}
	return s.store.DeleteGrayRule(ctx, migrationKey, ruleID)
}

// ListDiffRules 查询指定任务的 Diff 规则列表。
func (s *RuleService) ListDiffRules(ctx context.Context, migrationKey string) ([]*model.DiffRule, error) {
	return s.store.ListDiffRules(ctx, migrationKey)
}

// CreateDiffRule 校验并创建 Diff 规则（SCRIPT 类型自动校验 CEL 语法）。
func (s *RuleService) CreateDiffRule(ctx context.Context, rule *model.DiffRule) (*model.DiffRule, error) {
	if rule == nil || strings.TrimSpace(rule.MigrationKey) == "" || rule.RuleType == "" {
		return nil, fmt.Errorf("%w: migration_key and rule_type are required", model.ErrInvalidParam)
	}
	if err := s.validateDiffRuleScript(rule); err != nil {
		return nil, err
	}
	if rule.RuleID == "" {
		rule.RuleID = utils.NewID("dr")
	}
	if err := s.store.CreateDiffRule(ctx, rule); err != nil {
		return nil, err
	}
	return rule, nil
}

// UpdateDiffRule 校验并更新 Diff 规则（SCRIPT 类型自动校验 CEL 语法）。
func (s *RuleService) UpdateDiffRule(ctx context.Context, rule *model.DiffRule) (*model.DiffRule, error) {
	if rule == nil || strings.TrimSpace(rule.MigrationKey) == "" || strings.TrimSpace(rule.RuleID) == "" {
		return nil, fmt.Errorf("%w: migration_key and rule_id are required", model.ErrInvalidParam)
	}
	if err := s.validateDiffRuleScript(rule); err != nil {
		return nil, err
	}
	if err := s.store.UpdateDiffRule(ctx, rule); err != nil {
		return nil, err
	}
	return rule, nil
}

// UpdateDiffRuleEnable 切换指定 Diff 规则的启用状态。
func (s *RuleService) UpdateDiffRuleEnable(ctx context.Context, migrationKey, ruleID string, enable bool) (*model.DiffRule, error) {
	if strings.TrimSpace(migrationKey) == "" || strings.TrimSpace(ruleID) == "" {
		return nil, fmt.Errorf("%w: migration_key and rule_id are required", model.ErrInvalidParam)
	}
	rules, err := s.store.ListDiffRules(ctx, migrationKey)
	if err != nil {
		return nil, err
	}
	for _, r := range rules {
		if r.RuleID == ruleID {
			r.Enable = enable
			if err := s.store.UpdateDiffRule(ctx, r); err != nil {
				return nil, err
			}
			return r, nil
		}
	}
	return nil, fmt.Errorf("%w: diff rule %s", model.ErrNotFound, ruleID)
}

// DeleteDiffRule 删除指定 Diff 规则。
func (s *RuleService) DeleteDiffRule(ctx context.Context, migrationKey, ruleID string) error {
	if strings.TrimSpace(migrationKey) == "" || strings.TrimSpace(ruleID) == "" {
		return fmt.Errorf("%w: migration_key and rule_id are required", model.ErrInvalidParam)
	}
	return s.store.DeleteDiffRule(ctx, migrationKey, ruleID)
}

func (s *RuleService) validateDiffRuleScript(rule *model.DiffRule) error {
	if rule.RuleType == model.DiffRuleScript && s.celValidator != nil {
		if err := s.celValidator.ValidateCEL(rule.RuleValue); err != nil {
			return fmt.Errorf("%w: invalid CEL expression: %v", model.ErrInvalidParam, err)
		}
	}
	return nil
}
