package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/utils"
)

// AlertStore 定义告警规则与告警模板所需的最小存储接口。
type AlertStore interface {
	CreateAlertRule(ctx context.Context, rule *model.AlertRule) error
	UpdateAlertRule(ctx context.Context, rule *model.AlertRule) error
	ListAlertRules(ctx context.Context, migrationKey string) ([]*model.AlertRule, error)
	DeleteAlertRule(ctx context.Context, migrationKey, ruleID string) error

	CreateAlertTemplate(ctx context.Context, tpl *model.AlertTemplate) error
	UpdateAlertTemplate(ctx context.Context, tpl *model.AlertTemplate) error
	GetAlertTemplate(ctx context.Context, templateKey string) (*model.AlertTemplate, error)
	ListAlertTemplates(ctx context.Context) ([]*model.AlertTemplate, error)
}

// AlertService 封装告警规则与告警模板的校验、默认值填充及启停切换用例。
type AlertService struct {
	store AlertStore
}

// NewAlertService 创建告警配置管理应用服务。
func NewAlertService(store AlertStore) *AlertService {
	return &AlertService{store: store}
}

// ListAlertRules 查询指定任务的告警规则列表。
func (s *AlertService) ListAlertRules(ctx context.Context, migrationKey string) ([]*model.AlertRule, error) {
	return s.store.ListAlertRules(ctx, migrationKey)
}

// CreateAlertRule 创建告警规则，缺失渠道时默认 FEISHU，缺失 ID 时自动生成。
func (s *AlertService) CreateAlertRule(ctx context.Context, rule *model.AlertRule) (*model.AlertRule, error) {
	if rule == nil || strings.TrimSpace(rule.MigrationKey) == "" || strings.TrimSpace(rule.Name) == "" {
		return nil, fmt.Errorf("%w: migration_key and name are required", model.ErrInvalidParam)
	}
	if rule.Channel == "" {
		rule.Channel = model.AlertChannelFeishu
	}
	if rule.RuleID == "" {
		rule.RuleID = utils.NewID("ar")
	}
	if err := s.store.CreateAlertRule(ctx, rule); err != nil {
		return nil, err
	}
	return rule, nil
}

// UpdateAlertRule 更新告警规则配置。
func (s *AlertService) UpdateAlertRule(ctx context.Context, rule *model.AlertRule) (*model.AlertRule, error) {
	if rule == nil || strings.TrimSpace(rule.MigrationKey) == "" || strings.TrimSpace(rule.RuleID) == "" {
		return nil, fmt.Errorf("%w: migration_key and rule_id are required", model.ErrInvalidParam)
	}
	if rule.Channel == "" {
		rule.Channel = model.AlertChannelFeishu
	}
	if err := s.store.UpdateAlertRule(ctx, rule); err != nil {
		return nil, err
	}
	return rule, nil
}

// UpdateAlertRuleEnable 切换指定告警规则的启用状态。
func (s *AlertService) UpdateAlertRuleEnable(ctx context.Context, migrationKey, ruleID string, enable bool) (*model.AlertRule, error) {
	if strings.TrimSpace(migrationKey) == "" || strings.TrimSpace(ruleID) == "" {
		return nil, fmt.Errorf("%w: migration_key and rule_id are required", model.ErrInvalidParam)
	}
	rules, err := s.store.ListAlertRules(ctx, migrationKey)
	if err != nil {
		return nil, err
	}
	for _, r := range rules {
		if r.RuleID == ruleID {
			r.Enable = enable
			if err := s.store.UpdateAlertRule(ctx, r); err != nil {
				return nil, err
			}
			return r, nil
		}
	}
	return nil, fmt.Errorf("%w: alert rule %s", model.ErrNotFound, ruleID)
}

// DeleteAlertRule 删除指定的告警规则。
func (s *AlertService) DeleteAlertRule(ctx context.Context, migrationKey, ruleID string) error {
	if strings.TrimSpace(migrationKey) == "" || strings.TrimSpace(ruleID) == "" {
		return fmt.Errorf("%w: migration_key and rule_id are required", model.ErrInvalidParam)
	}
	return s.store.DeleteAlertRule(ctx, migrationKey, ruleID)
}

// ListAlertTemplates 返回全部告警模板列表。
func (s *AlertService) ListAlertTemplates(ctx context.Context) ([]*model.AlertTemplate, error) {
	return s.store.ListAlertTemplates(ctx)
}

// CreateAlertTemplate 创建告警模板，缺失渠道时默认 FEISHU。
func (s *AlertService) CreateAlertTemplate(ctx context.Context, tpl *model.AlertTemplate) (*model.AlertTemplate, error) {
	if tpl == nil || strings.TrimSpace(tpl.TemplateKey) == "" {
		return nil, fmt.Errorf("%w: template_key is required", model.ErrInvalidParam)
	}
	if tpl.Channel == "" {
		tpl.Channel = model.AlertChannelFeishu
	}
	if err := s.store.CreateAlertTemplate(ctx, tpl); err != nil {
		return nil, err
	}
	return tpl, nil
}

// UpdateAlertTemplate 全量更新告警模板。
func (s *AlertService) UpdateAlertTemplate(ctx context.Context, tpl *model.AlertTemplate) (*model.AlertTemplate, error) {
	if tpl == nil || strings.TrimSpace(tpl.TemplateKey) == "" {
		return nil, fmt.Errorf("%w: template_key is required", model.ErrInvalidParam)
	}
	if err := s.store.UpdateAlertTemplate(ctx, tpl); err != nil {
		return nil, err
	}
	return tpl, nil
}

// PatchAlertTemplate 按需部分更新告警模板字段（nil 字段保持原值）。
func (s *AlertService) PatchAlertTemplate(ctx context.Context, templateKey string, name *string, channel *model.AlertChannel, body *string) (*model.AlertTemplate, error) {
	if strings.TrimSpace(templateKey) == "" {
		return nil, fmt.Errorf("%w: template_key is required", model.ErrInvalidParam)
	}
	existing, err := s.store.GetAlertTemplate(ctx, templateKey)
	if err != nil {
		return nil, err
	}
	if name != nil && *name != "" {
		existing.Name = *name
	}
	if channel != nil && *channel != "" {
		existing.Channel = *channel
	}
	if body != nil {
		existing.Template = *body
	}
	if err := s.store.UpdateAlertTemplate(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}
