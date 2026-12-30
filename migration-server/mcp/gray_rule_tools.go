package mcp

import (
	"context"

	"github.com/HBulgat/migration-server/model"
)

// registerGrayRuleTools 注册灰度规则管理相关的 MCP 工具。
func (h *MCPHandler) registerGrayRuleTools() {
	h.addTool(toolDefinition{
		Name:        "migration_gray_rule_list",
		Description: "List all grayscale rules for a migration task.",
		InputSchema: objSchema(map[string]any{"migration_key": map[string]any{"type": "string"}}, "migration_key"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			k, err := reqStrArg(args, "migration_key")
			if err != nil {
				return nil, err
			}
			return h.deps.RuleService.ListGrayRules(ctx, k)
		},
	})

	h.addTool(toolDefinition{
		Name:        "migration_gray_rule_create",
		Description: "Create a grayscale rule. rule_type: PERCENTAGE (0-100), WHITELIST (JSON string array), BLACKLIST (JSON string array), or EXPRESSION (JMESPath).",
		InputSchema: objSchema(map[string]any{
			"migration_key": map[string]any{"type": "string"},
			"rule_type":     map[string]any{"type": "string", "enum": []string{"PERCENTAGE", "WHITELIST", "BLACKLIST", "EXPRESSION"}},
			"rule_value":    map[string]any{"type": "string"},
			"enable":        map[string]any{"type": "boolean"},
		}, "migration_key", "rule_type", "rule_value"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			k, err := reqStrArg(args, "migration_key")
			if err != nil {
				return nil, err
			}
			rt, err := reqStrArg(args, "rule_type")
			if err != nil {
				return nil, err
			}
			rv, err := reqStrArg(args, "rule_value")
			if err != nil {
				return nil, err
			}
			return h.deps.RuleService.CreateGrayRule(ctx, &model.GrayRule{
				MigrationKey: k,
				RuleType:     model.GrayRuleType(rt),
				RuleValue:    rv,
				Enable:       boolArg(args, "enable", true),
			})
		},
	})

	h.addTool(toolDefinition{
		Name:        "migration_gray_rule_update",
		Description: "Update an existing grayscale rule.",
		InputSchema: objSchema(map[string]any{
			"migration_key": map[string]any{"type": "string"},
			"rule_id":       map[string]any{"type": "string"},
			"rule_type":     map[string]any{"type": "string", "enum": []string{"PERCENTAGE", "WHITELIST", "BLACKLIST", "EXPRESSION"}},
			"rule_value":    map[string]any{"type": "string"},
			"enable":        map[string]any{"type": "boolean"},
		}, "migration_key", "rule_id", "rule_type", "rule_value"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			k, err := reqStrArg(args, "migration_key")
			if err != nil {
				return nil, err
			}
			id, err := reqStrArg(args, "rule_id")
			if err != nil {
				return nil, err
			}
			rt, err := reqStrArg(args, "rule_type")
			if err != nil {
				return nil, err
			}
			rv, err := reqStrArg(args, "rule_value")
			if err != nil {
				return nil, err
			}
			return h.deps.RuleService.UpdateGrayRule(ctx, &model.GrayRule{
				RuleID:       id,
				MigrationKey: k,
				RuleType:     model.GrayRuleType(rt),
				RuleValue:    rv,
				Enable:       boolArg(args, "enable", true),
			})
		},
	})

	h.addTool(toolDefinition{
		Name:        "migration_gray_rule_enable",
		Description: "Enable or disable a grayscale rule.",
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
			return h.deps.RuleService.UpdateGrayRuleEnable(ctx, k, id, boolArg(args, "enable", true))
		},
	})

	h.addTool(toolDefinition{
		Name:        "migration_gray_rule_delete",
		Description: "Delete a grayscale rule.",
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
			if err := h.deps.RuleService.DeleteGrayRule(ctx, k, id); err != nil {
				return nil, err
			}
			return map[string]any{"deleted": id}, nil
		},
	})
}
