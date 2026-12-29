package mcp

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/recordstore"
	"github.com/HBulgat/migration-server/utils"
)

func strArg(args map[string]any, key string) string {
	v, ok := args[key]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(fmt.Sprintf("%v", v))
}

func reqStrArg(args map[string]any, key string) (string, error) {
	s := strArg(args, key)
	if s == "" {
		return "", fmt.Errorf("missing required parameter: %s", key)
	}
	return s, nil
}

func intArg(args map[string]any, key string, def int) int {
	v, ok := args[key]
	if !ok || v == nil {
		return def
	}
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	default:
		return def
	}
}

func int64Arg(args map[string]any, key string) (int64, error) {
	v, ok := args[key]
	if !ok || v == nil {
		return 0, fmt.Errorf("missing required parameter: %s", key)
	}
	switch n := v.(type) {
	case float64:
		return int64(n), nil
	case int:
		return int64(n), nil
	case int64:
		return n, nil
	default:
		return 0, fmt.Errorf("invalid integer parameter: %s", key)
	}
}

func boolArg(args map[string]any, key string, def bool) bool {
	v, ok := args[key]
	if !ok || v == nil {
		return def
	}
	if b, ok := v.(bool); ok {
		return b
	}
	return def
}

func strSliceArg(args map[string]any, key string) []string {
	v, ok := args[key]
	if !ok || v == nil {
		return nil
	}
	raw, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		out = append(out, fmt.Sprintf("%v", item))
	}
	return out
}

func objSchema(props map[string]any, required ...string) map[string]any {
	s := map[string]any{
		"type":       "object",
		"properties": props,
	}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

func (s *server) registerAllResources() {
	s.addResource(resourceDefinition{
		URI:         "migration://tasks",
		Name:        "All Migration Tasks",
		Description: "JSON list of all configured migration tasks and their current stage (1-7).",
		MimeType:    "application/json",
		Reader: func(ctx context.Context) (any, error) {
			return s.deps.ConfigStore.ListTasks(ctx)
		},
	})
	s.addResource(resourceDefinition{
		URI:         "migration://statistics",
		Name:        "Global Diff Statistics",
		Description: "Aggregated diff comparison counts, diff rate, and average latencies across all tasks.",
		MimeType:    "application/json",
		Reader: func(ctx context.Context) (any, error) {
			return s.deps.RecordStore.Statistics(ctx, "", time.Time{}, time.Time{})
		},
	})
}

func (s *server) registerAllTools() {
	// --- Migration Tasks ---
	s.addTool(toolDefinition{
		Name:        "migration_task_list",
		Description: "List migration tasks. Optionally filter by migration_key substring.",
		InputSchema: objSchema(map[string]any{
			"migration_key": map[string]any{"type": "string", "description": "Optional substring filter"},
		}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			tasks, err := s.deps.ConfigStore.ListTasks(ctx)
			if err != nil {
				return nil, err
			}
			kw := strArg(args, "migration_key")
			if kw == "" {
				return tasks, nil
			}
			filtered := make([]*model.MigrationTask, 0)
			for _, t := range tasks {
				if strings.Contains(t.MigrationKey, kw) {
					filtered = append(filtered, t)
				}
			}
			return filtered, nil
		},
	})

	s.addTool(toolDefinition{
		Name:        "migration_task_get",
		Description: "Get details and current stage (1-7) of a single migration task.",
		InputSchema: objSchema(map[string]any{
			"migration_key": map[string]any{"type": "string"},
		}, "migration_key"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			k, err := reqStrArg(args, "migration_key")
			if err != nil {
				return nil, err
			}
			return s.deps.ConfigStore.GetTask(ctx, k)
		},
	})

	s.addTool(toolDefinition{
		Name:        "migration_task_create",
		Description: "Create a new migration task. Status: 1=OLD, 2=VALIDATION_GRAY, 3=VALIDATION_ALL, 4=GO_LIVE_GRAY, 5=GO_LIVE_ALL, 6=DECOMMISSIONING_GRAY, 7=DECOMMISSIONING_ALL.",
		InputSchema: objSchema(map[string]any{
			"migration_key": map[string]any{"type": "string"},
			"status":        map[string]any{"type": "integer", "description": "Initial stage 1-7 (default 1)"},
			"description":   map[string]any{"type": "string"},
		}, "migration_key"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			k, err := reqStrArg(args, "migration_key")
			if err != nil {
				return nil, err
			}
			st := model.MigrationTaskStatus(intArg(args, "status", 1))
			if !st.IsValid() {
				return nil, fmt.Errorf("invalid status (must be 1-7): %d", st)
			}
			task := &model.MigrationTask{
				MigrationKey: k,
				Status:       st,
				Description:  strArg(args, "description"),
			}
			if err := s.deps.ConfigStore.CreateTask(ctx, task); err != nil {
				return nil, err
			}
			return task, nil
		},
	})

	s.addTool(toolDefinition{
		Name:        "migration_task_update",
		Description: "Update a migration task's description and optionally its stage (1-7).",
		InputSchema: objSchema(map[string]any{
			"migration_key": map[string]any{"type": "string"},
			"status":        map[string]any{"type": "integer"},
			"description":   map[string]any{"type": "string"},
		}, "migration_key"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			k, err := reqStrArg(args, "migration_key")
			if err != nil {
				return nil, err
			}
			existing, err := s.deps.ConfigStore.GetTask(ctx, k)
			if err != nil {
				return nil, err
			}
			if st := intArg(args, "status", 0); st > 0 {
				ms := model.MigrationTaskStatus(st)
				if !ms.IsValid() {
					return nil, fmt.Errorf("invalid status (must be 1-7): %d", st)
				}
				existing.Status = ms
			}
			if _, ok := args["description"]; ok {
				existing.Description = strArg(args, "description")
			}
			if err := s.deps.ConfigStore.UpdateTask(ctx, existing); err != nil {
				return nil, err
			}
			return existing, nil
		},
	})

	s.addTool(toolDefinition{
		Name:        "migration_task_update_status",
		Description: "Switch a migration task to a target stage (1=OLD .. 7=DECOMMISSIONING_ALL). Check diff statistics before advancing past stage 3.",
		InputSchema: objSchema(map[string]any{
			"migration_key": map[string]any{"type": "string"},
			"status":        map[string]any{"type": "integer", "description": "Target stage 1-7"},
		}, "migration_key", "status"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			k, err := reqStrArg(args, "migration_key")
			if err != nil {
				return nil, err
			}
			st := model.MigrationTaskStatus(intArg(args, "status", 0))
			if !st.IsValid() {
				return nil, fmt.Errorf("invalid status (must be 1-7): %d", st)
			}
			existing, err := s.deps.ConfigStore.GetTask(ctx, k)
			if err != nil {
				return nil, err
			}
			existing.Status = st
			if err := s.deps.ConfigStore.UpdateTask(ctx, existing); err != nil {
				return nil, err
			}
			return existing, nil
		},
	})

	s.addTool(toolDefinition{
		Name:        "migration_task_delete",
		Description: "Delete a migration task by migration_key.",
		InputSchema: objSchema(map[string]any{
			"migration_key": map[string]any{"type": "string"},
		}, "migration_key"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			k, err := reqStrArg(args, "migration_key")
			if err != nil {
				return nil, err
			}
			if err := s.deps.ConfigStore.DeleteTask(ctx, k); err != nil {
				return nil, err
			}
			return map[string]any{"deleted": k}, nil
		},
	})

	// --- Gray Rules ---
	s.addTool(toolDefinition{
		Name:        "migration_gray_rule_list",
		Description: "List all grayscale rules for a migration task.",
		InputSchema: objSchema(map[string]any{"migration_key": map[string]any{"type": "string"}}, "migration_key"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			k, err := reqStrArg(args, "migration_key")
			if err != nil {
				return nil, err
			}
			return s.deps.ConfigStore.ListGrayRules(ctx, k)
		},
	})

	s.addTool(toolDefinition{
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
			rule := &model.GrayRule{
				RuleID:       utils.NewID("gr"),
				MigrationKey: k,
				RuleType:     model.GrayRuleType(rt),
				RuleValue:    rv,
				Enable:       boolArg(args, "enable", true),
			}
			if err := s.deps.ConfigStore.CreateGrayRule(ctx, rule); err != nil {
				return nil, err
			}
			return rule, nil
		},
	})

	s.addTool(toolDefinition{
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
			rule := &model.GrayRule{
				RuleID:       id,
				MigrationKey: k,
				RuleType:     model.GrayRuleType(rt),
				RuleValue:    rv,
				Enable:       boolArg(args, "enable", true),
			}
			if err := s.deps.ConfigStore.UpdateGrayRule(ctx, rule); err != nil {
				return nil, err
			}
			return rule, nil
		},
	})

	s.addTool(toolDefinition{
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
			rules, err := s.deps.ConfigStore.ListGrayRules(ctx, k)
			if err != nil {
				return nil, err
			}
			for _, r := range rules {
				if r.RuleID == id {
					r.Enable = boolArg(args, "enable", true)
					if err := s.deps.ConfigStore.UpdateGrayRule(ctx, r); err != nil {
						return nil, err
					}
					return r, nil
				}
			}
			return nil, fmt.Errorf("gray rule not found: %s", id)
		},
	})

	s.addTool(toolDefinition{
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
			if err := s.deps.ConfigStore.DeleteGrayRule(ctx, k, id); err != nil {
				return nil, err
			}
			return map[string]any{"deleted": id}, nil
		},
	})

	// --- Diff Rules ---
	s.addTool(toolDefinition{
		Name:        "migration_diff_rule_list",
		Description: "List all diff rules for a migration task.",
		InputSchema: objSchema(map[string]any{"migration_key": map[string]any{"type": "string"}}, "migration_key"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			k, err := reqStrArg(args, "migration_key")
			if err != nil {
				return nil, err
			}
			return s.deps.ConfigStore.ListDiffRules(ctx, k)
		},
	})

	s.addTool(toolDefinition{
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
			if model.DiffRuleType(rt) == model.DiffRuleScript && s.deps.DiffEngine != nil {
				if err := s.deps.DiffEngine.ValidateCEL(rv); err != nil {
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
			if err := s.deps.ConfigStore.CreateDiffRule(ctx, rule); err != nil {
				return nil, err
			}
			return rule, nil
		},
	})

	s.addTool(toolDefinition{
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
			if model.DiffRuleType(rt) == model.DiffRuleScript && s.deps.DiffEngine != nil {
				if err := s.deps.DiffEngine.ValidateCEL(rv); err != nil {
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
			if err := s.deps.ConfigStore.UpdateDiffRule(ctx, rule); err != nil {
				return nil, err
			}
			return rule, nil
		},
	})

	s.addTool(toolDefinition{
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
			rules, err := s.deps.ConfigStore.ListDiffRules(ctx, k)
			if err != nil {
				return nil, err
			}
			for _, r := range rules {
				if r.RuleID == id {
					r.Enable = boolArg(args, "enable", true)
					if err := s.deps.ConfigStore.UpdateDiffRule(ctx, r); err != nil {
						return nil, err
					}
					return r, nil
				}
			}
			return nil, fmt.Errorf("diff rule not found: %s", id)
		},
	})

	s.addTool(toolDefinition{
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
			if err := s.deps.ConfigStore.DeleteDiffRule(ctx, k, id); err != nil {
				return nil, err
			}
			return map[string]any{"deleted": id}, nil
		},
	})

	// --- Diff Records & Statistics ---
	s.addTool(toolDefinition{
		Name:        "migration_diff_record_list",
		Description: "Search paginated diff comparison records by migration_key, trace_id, and has_diff ('true' or 'false').",
		InputSchema: objSchema(map[string]any{
			"migration_key": map[string]any{"type": "string"},
			"trace_id":      map[string]any{"type": "string"},
			"has_diff":      map[string]any{"type": "string", "enum": []string{"", "true", "false"}},
			"page":          map[string]any{"type": "integer"},
			"page_size":     map[string]any{"type": "integer"},
		}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			filter := recordstore.ListFilter{
				MigrationKey: strArg(args, "migration_key"),
				TraceID:      strArg(args, "trace_id"),
				Page:         intArg(args, "page", 1),
				PageSize:     intArg(args, "page_size", 20),
			}
			switch strArg(args, "has_diff") {
			case "true":
				b := true
				filter.HasDiff = &b
			case "false":
				b := false
				filter.HasDiff = &b
			}
			return s.deps.RecordStore.List(ctx, filter)
		},
	})

	s.addTool(toolDefinition{
		Name:        "migration_diff_record_detail",
		Description: "Fetch full old/new JSON payloads and field-level diff items for a specific diff record ID.",
		InputSchema: objSchema(map[string]any{
			"id": map[string]any{"type": "integer"},
		}, "id"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			id, err := int64Arg(args, "id")
			if err != nil {
				return nil, err
			}
			return s.deps.RecordStore.GetByID(ctx, id)
		},
	})

	s.addTool(toolDefinition{
		Name:        "migration_diff_statistics",
		Description: "Get aggregated diff statistics (total_count, diff_count, diff_rate, avg latencies) globally or for a single migration_key.",
		InputSchema: objSchema(map[string]any{
			"migration_key": map[string]any{"type": "string"},
			"start_time":    map[string]any{"type": "string", "description": "Optional RFC3339 start timestamp"},
			"end_time":      map[string]any{"type": "string", "description": "Optional RFC3339 end timestamp"},
		}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			var start, end time.Time
			if raw := strArg(args, "start_time"); raw != "" {
				t, err := time.Parse(time.RFC3339, raw)
				if err != nil {
					return nil, fmt.Errorf("invalid start_time: %w", err)
				}
				start = t
			}
			if raw := strArg(args, "end_time"); raw != "" {
				t, err := time.Parse(time.RFC3339, raw)
				if err != nil {
					return nil, fmt.Errorf("invalid end_time: %w", err)
				}
				end = t
			}
			return s.deps.RecordStore.Statistics(ctx, strArg(args, "migration_key"), start, end)
		},
	})

	// --- Alert Rules ---
	s.addTool(toolDefinition{
		Name:        "migration_alert_rule_list",
		Description: "List alert rules for a migration task.",
		InputSchema: objSchema(map[string]any{"migration_key": map[string]any{"type": "string"}}, "migration_key"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			k, err := reqStrArg(args, "migration_key")
			if err != nil {
				return nil, err
			}
			return s.deps.ConfigStore.ListAlertRules(ctx, k)
		},
	})

	s.addTool(toolDefinition{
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
			if err := s.deps.ConfigStore.CreateAlertRule(ctx, rule); err != nil {
				return nil, err
			}
			return rule, nil
		},
	})

	s.addTool(toolDefinition{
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
			if err := s.deps.ConfigStore.UpdateAlertRule(ctx, rule); err != nil {
				return nil, err
			}
			return rule, nil
		},
	})

	s.addTool(toolDefinition{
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
			rules, err := s.deps.ConfigStore.ListAlertRules(ctx, k)
			if err != nil {
				return nil, err
			}
			for _, r := range rules {
				if r.RuleID == id {
					r.Enable = boolArg(args, "enable", true)
					if err := s.deps.ConfigStore.UpdateAlertRule(ctx, r); err != nil {
						return nil, err
					}
					return r, nil
				}
			}
			return nil, fmt.Errorf("alert rule not found: %s", id)
		},
	})

	s.addTool(toolDefinition{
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
			if err := s.deps.ConfigStore.DeleteAlertRule(ctx, k, id); err != nil {
				return nil, err
			}
			return map[string]any{"deleted": id}, nil
		},
	})

	// --- Alert Templates ---
	s.addTool(toolDefinition{
		Name:        "migration_alert_template_list",
		Description: "List all alert message templates.",
		InputSchema: objSchema(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return s.deps.ConfigStore.ListAlertTemplates(ctx)
		},
	})

	s.addTool(toolDefinition{
		Name:        "migration_alert_template_create",
		Description: "Create an alert JSON template. Placeholders: ${migrationKey}, ${traceId}, ${diffItemCount}, ${diffDetails}, ${errorSummary}.",
		InputSchema: objSchema(map[string]any{
			"template_key": map[string]any{"type": "string"},
			"name":         map[string]any{"type": "string"},
			"channel":      map[string]any{"type": "string"},
			"template":     map[string]any{"type": "string"},
		}, "template_key", "name", "template"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			tk, err := reqStrArg(args, "template_key")
			if err != nil {
				return nil, err
			}
			name, err := reqStrArg(args, "name")
			if err != nil {
				return nil, err
			}
			body, err := reqStrArg(args, "template")
			if err != nil {
				return nil, err
			}
			ch := model.AlertChannel(strArg(args, "channel"))
			if ch == "" {
				ch = model.AlertChannelFeishu
			}
			tpl := &model.AlertTemplate{
				TemplateKey: tk,
				Name:        name,
				Channel:     ch,
				Template:    body,
			}
			if err := s.deps.ConfigStore.CreateAlertTemplate(ctx, tpl); err != nil {
				return nil, err
			}
			return tpl, nil
		},
	})

	s.addTool(toolDefinition{
		Name:        "migration_alert_template_update",
		Description: "Update an existing alert JSON template.",
		InputSchema: objSchema(map[string]any{
			"template_key": map[string]any{"type": "string"},
			"name":         map[string]any{"type": "string"},
			"channel":      map[string]any{"type": "string"},
			"template":     map[string]any{"type": "string"},
		}, "template_key"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			tk, err := reqStrArg(args, "template_key")
			if err != nil {
				return nil, err
			}
			existing, err := s.deps.ConfigStore.GetAlertTemplate(ctx, tk)
			if err != nil {
				return nil, err
			}
			if v := strArg(args, "name"); v != "" {
				existing.Name = v
			}
			if v := strArg(args, "channel"); v != "" {
				existing.Channel = model.AlertChannel(v)
			}
			if _, ok := args["template"]; ok {
				existing.Template = strArg(args, "template")
			}
			if err := s.deps.ConfigStore.UpdateAlertTemplate(ctx, existing); err != nil {
				return nil, err
			}
			return existing, nil
		},
	})
}
