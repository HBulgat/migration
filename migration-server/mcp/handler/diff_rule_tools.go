package handler

import (
	"context"
	"fmt"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/utils"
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
			return h.deps.ConfigStore.ListDiffRules(ctx, k)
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
			rv := strArg(args, "rule_value")
			if model.DiffRuleType(rt) == model.DiffRuleScript && h.deps.DiffEngine != nil {
				if err := h.deps.DiffEngine.ValidateCEL(rv); err != nil {
					return nil, fmt.Errorf("invalid CEL script: %w", err)
				}
			}
			rule := &model.DiffRule{
				RuleID:       utils.NewID("dr"),
				MigrationKey: k,
				RuleType:     model.DiffRuleType(rt),
				FieldPath:    fp,
				RuleValue:    rv,
				Weight:       intArg(args, "weight", 10),
				Enable:       boolArg(args, "enable", true),
			}
			if err := h.deps.ConfigStore.CreateDiffRule(ctx, rule); err != nil {
				return nil, err
			}
			return rule, nil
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
			rv := strArg(args, "rule_value")
			if model.DiffRuleType(rt) == model.DiffRuleScript && h.deps.DiffEngine != nil {
				if err := h.deps.DiffEngine.ValidateCEL(rv); err != nil {
					return nil, fmt.Errorf("invalid CEL script: %w", err)
				}
			}
			rule := &model.DiffRule{
				RuleID:       id,
				MigrationKey: k,
				RuleType:     model.DiffRuleType(rt),
				FieldPath:    fp,
				RuleValue:    rv,
				Weight:       intArg(args, "weight", 10),
				Enable:       boolArg(args, "enable", true),
			}
			if err := h.deps.ConfigStore.UpdateDiffRule(ctx, rule); err != nil {
				return nil, err
			}
			return rule, nil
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
			rules, err := h.deps.ConfigStore.ListDiffRules(ctx, k)
			if err != nil {
				return nil, err
			}
			for _, r := range rules {
				if r.RuleID == id {
					r.Enable = boolArg(args, "enable", true)
					if err := h.deps.ConfigStore.UpdateDiffRule(ctx, r); err != nil {
						return nil, err
					}
					return r, nil
				}
			}
			return nil, fmt.Errorf("diff rule not found: %s", id)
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
			if err := h.deps.ConfigStore.DeleteDiffRule(ctx, k, id); err != nil {
				return nil, err
			}
			return map[string]any{"deleted": id}, nil
		},
	})
}
