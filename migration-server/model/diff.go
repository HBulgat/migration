package model

import "time"

type DiffType string

const (
	DiffTypeAdd    DiffType = "ADD"
	DiffTypeRemove DiffType = "REMOVE"
	DiffTypeModify DiffType = "MODIFY"
)

type DiffItem struct {
	FieldPath string   `json:"field_path"`
	OldValue  *string  `json:"old_value"`
	NewValue  *string  `json:"new_value"`
	DiffType  DiffType `json:"diff_type"`
}

type DiffRecord struct {
	ID                int64     `json:"id"`
	MigrationKey      string    `json:"migration_key"`
	TraceID           string    `json:"trace_id"`
	OldResponse       string    `json:"old_response"`
	NewResponse       string    `json:"new_response"`
	DiffResults       string    `json:"diff_results"`
	HasDiff           bool      `json:"has_diff"`
	DiffType          string    `json:"diff_type"`
	GrayParam         string    `json:"gray_param"`
	OldCostTimeMs     int       `json:"old_cost_time_ms"`
	NewCostTimeMs     int       `json:"new_cost_time_ms"`
	TotalCostMs       int       `json:"total_cost_time_ms"`
	CreateTime        time.Time `json:"create_time"`
	OldSuccess        *bool     `json:"old_success"`
	NewSuccess        *bool     `json:"new_success"`
	OldErrorMessage   string    `json:"old_error_message"`
	NewErrorMessage   string    `json:"new_error_message"`
	OldRequestParams  string    `json:"old_request_params"`
	NewRequestParams  string    `json:"new_request_params"`
	MigrationStatus   *int      `json:"migration_status"`
	GrayRules         string    `json:"gray_rules"`
	GrayHit           *bool     `json:"gray_hit"`
	FallbackTriggered *bool     `json:"fallback_triggered"`
}
