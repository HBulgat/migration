package handler

import (
	"context"
	"time"
)

// registerAllResources 注册全部只读 MCP 资源。
func (h *MCPHandler) registerAllResources() {
	h.addResource(resourceDefinition{
		URI:         "migration://tasks",
		Name:        "All Migration Tasks",
		Description: "JSON list of all configured migration tasks and their current stage (1-7).",
		MimeType:    "application/json",
		Reader: func(ctx context.Context) (any, error) {
			return h.deps.ConfigStore.ListTasks(ctx)
		},
	})
	h.addResource(resourceDefinition{
		URI:         "migration://statistics",
		Name:        "Global Diff Statistics",
		Description: "Aggregated diff comparison counts, diff rate, and average latencies across all tasks.",
		MimeType:    "application/json",
		Reader: func(ctx context.Context) (any, error) {
			return h.deps.RecordStore.Statistics(ctx, "", time.Time{}, time.Time{})
		},
	})
}
