package mcp

import (
	"context"

	"github.com/HBulgat/migration-server/model"
)

// registerDiffRuleTools 注册 Diff 规则管理相关的 MCP 工具。
func (h *MCPHandler) registerDiffRuleTools() {
	h.addTool(toolDefinition{
		Name:        "migration_diff_rule_list",
		Description: "List all diff rules for a migration task.",
		InputSchema: objSchema(map[string]any{"migration_key": map[string]any{"type": "string"}}, "migration_key"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			k, err := reqStrArg(args, "migration_key")
			if err != nil {
				return nil, err
			}
			return h.deps.RuleService.ListDiffRules(ctx, k)
		},
	})

	h.addTool(toolDefinition{
		Name:        "migration_diff_rule_create",
		Description: "Create a diff rule. rule_type: IGNORE, TOLERANCE (numeric abs tolerance), SORT (array sort key), SCRIPT (CEL expression returning true to ignore; vars: oldValue, newValue, fieldPath, diffType).",
		InputSchema: objSchema(map[string]any{
			"migration_key": map[string]any{"type": "string"},
			"rule_type":     map[string]any{"type": "string", "enum": []string{"IGNORE", "TOLERANCE", "SORT", "SCRIPT"}},
			"field_path":    map[string]any{"type": "string"},
			"rule_value":    map[string]any{"type": "string"},
			"weight":        map[string]any{"type": "integer"},
			"enable":        map[string]any{"type": "boolean"},
		}, "migration_key", "rule_type", "field_path"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			k, err := reqStrArg(args, "migration_key")
			if err != nil {
				return nil, err
			}
			rt, err := reqStrArg(args, "rule_type")
			if err != nil {
				return nil, err
			}
			fp, err := reqStrArg(args, "field_path")
			if err != nil {
				return nil, err
			}
			return h.deps.RuleService.CreateDiffRule(ctx, &model.DiffRule{
				MigrationKey: k,
				RuleType:     model.DiffRuleType(rt),
				FieldPath:    fp,
				RuleValue:    strArg(args, "rule_value"),
				Weight:       intArg(args, "weight", 10),
				Enable:       boolArg(args, "enable", true),
			})
		},
	})

	h.addTool(toolDefinition{
		Name:        "migration_diff_rule_update",
		Description: "Update an existing diff rule.",
		InputSchema: objSchema(map[string]any{
			"migration_key": map[string]any{"type": "string"},
			"rule_id":       map[string]any{"type": "string"},
			"rule_type":     map[string]any{"type": "string", "enum": []string{"IGNORE", "TOLERANCE", "SORT", "SCRIPT"}},
			"field_path":    map[string]any{"type": "string"},
			"rule_value":    map[string]any{"type": "string"},
			"weight":        map[string]any{"type": "integer"},
			"enable":        map[string]any{"type": "boolean"},
		}, "migration_key", "rule_id", "rule_type", "field_path"),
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
			fp, err := reqStrArg(args, "field_path")
			if err != nil {
				return nil, err
			}
			return h.deps.RuleService.UpdateDiffRule(ctx, &model.DiffRule{
				RuleID:       id,
				MigrationKey: k,
				RuleType:     model.DiffRuleType(rt),
				FieldPath:    fp,
				RuleValue:    strArg(args, "rule_value"),
				Weight:       intArg(args, "weight", 10),
				Enable:       boolArg(args, "enable", true),
			})
		},
	})

	h.addTool(toolDefinition{
		Name:        "migration_diff_rule_enable",
		Description: "Enable or disable a diff rule.",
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
			return h.deps.RuleService.UpdateDiffRuleEnable(ctx, k, id, boolArg(args, "enable", true))
		},
	})

	h.addTool(toolDefinition{
		Name:        "migration_diff_rule_delete",
		Description: "Delete a diff rule.",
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
			if err := h.deps.RuleService.DeleteDiffRule(ctx, k, id); err != nil {
				return nil, err
			}
			return map[string]any{"deleted": id}, nil
		},
	})
}
