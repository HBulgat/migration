package mcp

import (
	"context"
	"fmt"
	"time"
)

// registerSDKTokenTools 注册线上服务 SDK 凭证管理相关的 MCP 工具。
func (h *MCPHandler) registerSDKTokenTools() {
	h.addTool(toolDefinition{
		Name:        "migration_sdk_token_list",
		Description: "List all issued SDK tokens for online services (masked prefix only, never plaintext).",
		InputSchema: objSchema(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return h.deps.SDKTokenService.List(ctx)
		},
	})

	h.addTool(toolDefinition{
		Name:        "migration_sdk_token_create",
		Description: "Generate a new SDK token for an online service. Returns the plaintext token once.",
		InputSchema: objSchema(map[string]any{
			"name":        map[string]any{"type": "string", "description": "Service name, e.g. order-service-prod"},
			"description": map[string]any{"type": "string"},
			"expires_at":  map[string]any{"type": "string", "description": "Optional RFC3339 expiration timestamp"},
		}, "name"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			name, err := reqStrArg(args, "name")
			if err != nil {
				return nil, err
			}
			var exp *time.Time
			if raw := strArg(args, "expires_at"); raw != "" {
				t, err := time.Parse(time.RFC3339, raw)
				if err != nil {
					return nil, fmt.Errorf("invalid expires_at: %w", err)
				}
				exp = &t
			}
			return h.deps.SDKTokenService.Create(ctx, name, strArg(args, "description"), exp)
		},
	})

	h.addTool(toolDefinition{
		Name:        "migration_sdk_token_enable",
		Description: "Enable or disable an issued SDK token.",
		InputSchema: objSchema(map[string]any{
			"token_id": map[string]any{"type": "string"},
			"enable":   map[string]any{"type": "boolean"},
		}, "token_id", "enable"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			id, err := reqStrArg(args, "token_id")
			if err != nil {
				return nil, err
			}
			return h.deps.SDKTokenService.UpdateEnable(ctx, id, boolArg(args, "enable", true))
		},
	})

	h.addTool(toolDefinition{
		Name:        "migration_sdk_token_delete",
		Description: "Permanently revoke and delete an SDK token.",
		InputSchema: objSchema(map[string]any{
			"token_id": map[string]any{"type": "string"},
		}, "token_id"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			id, err := reqStrArg(args, "token_id")
			if err != nil {
				return nil, err
			}
			if err := h.deps.SDKTokenService.Delete(ctx, id); err != nil {
				return nil, err
			}
			return map[string]any{"deleted": id}, nil
		},
	})
}
