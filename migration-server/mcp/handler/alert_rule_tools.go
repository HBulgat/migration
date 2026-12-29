package handler

import (
	"context"
	"fmt"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/utils"
)

// registerAlertRuleTools 注册告警规则管理相关的 MCP 工具。
func (h *MCPHandler) registerAlertRuleTools() {
	h.addTool(toolDefinition{
		Name:        "migration_alert_rule_list",
		Description: "List alert rules for a migration task.",
		InputSchema: objSchema(map[string]any{"migration_key": map[string]any{"type": "string"}}, "migration_key"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			k, err := reqStrArg(args, "migration_key")
			if err != nil {
				return nil, err
			}
			return h.deps.ConfigStore.ListAlertRules(ctx, k)
		},
	})

	h.addTool(toolDefinition{
		Name:        "migration_alert_rule_create",
		Description: "Create an alert rule (e.g. Feishu webhook) for a migration task.",
		InputSchema: objSchema(map[string]any{
			"migration_key": map[string]any{"type": "string"},
			"name":          map[string]any{"type": "string"},
			"channel":       map[string]any{"type": "string"},
			"template_key":  map[string]any{"type": "string"},
			"receivers":     map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"enable":        map[string]any{"type": "boolean"},
		}, "migration_key", "name"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			k, err := reqStrArg(args, "migration_key")
			if err != nil {
				return nil, err
			}
			name, err := reqStrArg(args, "name")
			if err != nil {
				return nil, err
			}
			ch := model.AlertChannel(strArg(args, "channel"))
			if ch == "" {
				ch = model.AlertChannelFeishu
			}
			rule := &model.AlertRule{
				RuleID:       utils.NewID("ar"),
				MigrationKey: k,
				Name:         name,
				Channel:      ch,
				TemplateKey:  strArg(args, "template_key"),
				Receivers:    strSliceArg(args, "receivers"),
				Enable:       boolArg(args, "enable", true),
			}
			if err := h.deps.ConfigStore.CreateAlertRule(ctx, rule); err != nil {
				return nil, err
			}
			return rule, nil
		},
	})

	h.addTool(toolDefinition{
		Name:        "migration_alert_rule_update",
		Description: "Update an existing alert rule.",
		InputSchema: objSchema(map[string]any{
			"migration_key": map[string]any{"type": "string"},
			"rule_id":       map[string]any{"type": "string"},
			"name":          map[string]any{"type": "string"},
			"channel":       map[string]any{"type": "string"},
			"template_key":  map[string]any{"type": "string"},
			"receivers":     map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"enable":        map[string]any{"type": "boolean"},
		}, "migration_key", "rule_id"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			k, err := reqStrArg(args, "migration_key")
			if err != nil {
				return nil, err
			}
			id, err := reqStrArg(args, "rule_id")
			if err != nil {
				return nil, err
			}
			ch := model.AlertChannel(strArg(args, "channel"))
			if ch == "" {
				ch = model.AlertChannelFeishu
			}
			rule := &model.AlertRule{
				RuleID:       id,
				MigrationKey: k,
				Name:         strArg(args, "name"),
				Channel:      ch,
				TemplateKey:  strArg(args, "template_key"),
				Receivers:    strSliceArg(args, "receivers"),
				Enable:       boolArg(args, "enable", true),
			}
			if err := h.deps.ConfigStore.UpdateAlertRule(ctx, rule); err != nil {
				return nil, err
			}
			return rule, nil
		},
	})

	h.addTool(toolDefinition{
		Name:        "migration_alert_rule_enable",
		Description: "Enable or disable an alert rule.",
		InputSchema: objSchema(map[string]any{
			"migration_key": map[string]any{"type": "string"},
			"rule_id":       map[string]any{"type": "string"},
			"enable":        map[string]any{"type": "boolean"},
		}, "migration_key", "rule_id", "enable"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			k, err := reqStrArg(args, "migration_key")
			if err != nil {
				return nil, err
			}
			id, err := reqStrArg(args, "rule_id")
			if err != nil {
				return nil, err
			}
			rules, err := h.deps.ConfigStore.ListAlertRules(ctx, k)
			if err != nil {
				return nil, err
			}
			for _, r := range rules {
				if r.RuleID == id {
					r.Enable = boolArg(args, "enable", true)
					if err := h.deps.ConfigStore.UpdateAlertRule(ctx, r); err != nil {
						return nil, err
					}
					return r, nil
				}
			}
			return nil, fmt.Errorf("alert rule not found: %s", id)
		},
	})

	h.addTool(toolDefinition{
		Name:        "migration_alert_rule_delete",
		Description: "Delete an alert rule.",
		InputSchema: objSchema(map[string]any{
			"migration_key": map[string]any{"type": "string"},
			"rule_id":       map[string]any{"type": "string"},
		}, "migration_key", "rule_id"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			k, err := reqStrArg(args, "migration_key")
			if err != nil {
				return nil, err
			}
			id, err := reqStrArg(args, "rule_id")
			if err != nil {
				return nil, err
			}
			if err := h.deps.ConfigStore.DeleteAlertRule(ctx, k, id); err != nil {
				return nil, err
			}
			return map[string]any{"deleted": id}, nil
		},
	})
}
