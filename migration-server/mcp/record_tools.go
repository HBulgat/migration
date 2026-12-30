package mcp

import (
	"context"
	"fmt"
	"time"

	"github.com/HBulgat/migration-server/store/recordstore"
)

// registerRecordTools 注册 Diff 记录检索与统计相关的 MCP 工具。
func (h *MCPHandler) registerRecordTools() {
	h.addTool(toolDefinition{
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
			return h.deps.RecordService.List(ctx, filter)
		},
	})

	h.addTool(toolDefinition{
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
			return h.deps.RecordService.Detail(ctx, id)
		},
	})

	h.addTool(toolDefinition{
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
			return h.deps.RecordService.Statistics(ctx, strArg(args, "migration_key"), start, end)
		},
	})
}
