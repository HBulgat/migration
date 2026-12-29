package handler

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
			return h.deps.ConfigStore.ListAlertTemplates(ctx)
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
			if err := h.deps.ConfigStore.CreateAlertTemplate(ctx, tpl); err != nil {
				return nil, err
			}
			return tpl, nil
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
			existing, err := h.deps.ConfigStore.GetAlertTemplate(ctx, tk)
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
			if err := h.deps.ConfigStore.UpdateAlertTemplate(ctx, existing); err != nil {
				return nil, err
			}
			return existing, nil
		},
	})
}
