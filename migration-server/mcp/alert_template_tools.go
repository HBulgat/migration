package mcp

import (
	"context"

	"github.com/HBulgat/migration-server/model"
)

// registerAlertTemplateTools 注册告警消息模板管理相关的 MCP 工具。
func (h *MCPHandler) registerAlertTemplateTools() {
	h.addTool(toolDefinition{
		Name:        "migration_alert_template_list",
		Description: "List all alert message templates.",
		InputSchema: objSchema(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return h.deps.AlertService.ListAlertTemplates(ctx)
		},
	})

	h.addTool(toolDefinition{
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
			return h.deps.AlertService.CreateAlertTemplate(ctx, &model.AlertTemplate{
				TemplateKey: tk,
				Name:        name,
				Channel:     model.AlertChannel(strArg(args, "channel")),
				Template:    body,
			})
		},
	})

	h.addTool(toolDefinition{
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
			var namePtr *string
			if v := strArg(args, "name"); v != "" {
				namePtr = &v
			}
			var chPtr *model.AlertChannel
			if v := strArg(args, "channel"); v != "" {
				ch := model.AlertChannel(v)
				chPtr = &ch
			}
			var bodyPtr *string
			if _, ok := args["template"]; ok {
				b := strArg(args, "template")
				bodyPtr = &b
			}
			return h.deps.AlertService.PatchAlertTemplate(ctx, tk, namePtr, chPtr, bodyPtr)
		},
	})
}
