package handler

import (
	"context"
	"fmt"
	"strings"

	"github.com/HBulgat/migration-server/model"
)

// registerTaskTools 注册迁移任务管理相关的 MCP 工具。
func (h *MCPHandler) registerTaskTools() {
	h.addTool(toolDefinition{
		Name:        "migration_task_list",
		Description: "List migration tasks. Optionally filter by migration_key substring.",
		InputSchema: objSchema(map[string]any{
			"migration_key": map[string]any{"type": "string", "description": "Optional substring filter"},
		}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			tasks, err := h.deps.ConfigStore.ListTasks(ctx)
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

	h.addTool(toolDefinition{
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
			return h.deps.ConfigStore.GetTask(ctx, k)
		},
	})

	h.addTool(toolDefinition{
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
			if err := h.deps.ConfigStore.CreateTask(ctx, task); err != nil {
				return nil, err
			}
			return task, nil
		},
	})

	h.addTool(toolDefinition{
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
			existing, err := h.deps.ConfigStore.GetTask(ctx, k)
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
			if err := h.deps.ConfigStore.UpdateTask(ctx, existing); err != nil {
				return nil, err
			}
			return existing, nil
		},
	})

	h.addTool(toolDefinition{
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
			existing, err := h.deps.ConfigStore.GetTask(ctx, k)
			if err != nil {
				return nil, err
			}
			existing.Status = st
			if err := h.deps.ConfigStore.UpdateTask(ctx, existing); err != nil {
				return nil, err
			}
			return existing, nil
		},
	})

	h.addTool(toolDefinition{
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
			if err := h.deps.ConfigStore.DeleteTask(ctx, k); err != nil {
				return nil, err
			}
			return map[string]any{"deleted": k}, nil
		},
	})
}
