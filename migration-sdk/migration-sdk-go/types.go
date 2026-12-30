package migration

// TaskStatus 表示 7 个渐进式接口迁移阶段（1-7）。
type TaskStatus int

const (
	StatusOld                 TaskStatus = 1
	StatusValidationGray      TaskStatus = 2
	StatusValidationAll       TaskStatus = 3
	StatusGoLiveGray          TaskStatus = 4
	StatusGoLiveAll           TaskStatus = 5
	StatusDecommissioningGray TaskStatus = 6
	StatusDecommissioningAll  TaskStatus = 7
)

type GrayRuleType string

const (
	GrayRulePercentage GrayRuleType = "PERCENTAGE"
	GrayRuleWhitelist  GrayRuleType = "WHITELIST"
	GrayRuleBlacklist  GrayRuleType = "BLACKLIST"
	GrayRuleExpression GrayRuleType = "EXPRESSION"
)

type GrayRule struct {
	RuleID       string       `json:"rule_id"`
	MigrationKey string       `json:"migration_key"`
	RuleType     GrayRuleType `json:"rule_type"`
	RuleValue    string       `json:"rule_value"`
	Enable       bool         `json:"enable"`
}

type MigrationTask struct {
	MigrationKey string     `json:"migration_key"`
	Status       TaskStatus `json:"status"`
	Description  string     `json:"description"`
}

type Config struct {
	ConfigCenterClient      ConfigCenterClientConfig `json:"config_center_client"`
	DiffReporter            DiffReporterConfig       `json:"diff_reporter"`
	AsyncWaitTimeoutSeconds int                      `json:"async_wait_timeout_seconds"`
}

type ConfigCenterClientConfig struct {
	Enable                      bool   `json:"enable"`
	Address                     string `json:"address"`
	InternalToken               string `json:"internal_token"`
	TimeoutSeconds              int    `json:"timeout_seconds"`
	CacheEnable                 bool   `json:"cache_enable"`
	CacheRefreshIntervalSeconds int    `json:"cache_refresh_interval_seconds"`
}

type DiffReporterConfig struct {
	Enable         bool   `json:"enable"`
	Address        string `json:"address"`
	InternalToken  string `json:"internal_token"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	QueueSize      int    `json:"queue_size"`
	WorkerCount    int    `json:"worker_count"`
}

// Function 是 Client.Wrap 使用的通用目标函数签名。
type Function func(args ...interface{}) (interface{}, error)

// ParamHandler 从调用入参中提取灰度匹配参数。
type ParamHandler func(args ...interface{}) map[string]interface{}

// PostProcessor 可选地在 Diff 序列化前对新旧返回结果进行脱敏或裁剪。
type PostProcessor interface {
	Process(migrationKey string, oldResult, newResult interface{}) (interface{}, interface{})
}

type DiffRequest struct {
	MigrationKey      string `json:"migration_key"`
	TraceID           string `json:"trace_id,omitempty"`
	OldJSON           string `json:"old_json,omitempty"`
	NewJSON           string `json:"new_json,omitempty"`
	OldCostTimeMs     int    `json:"old_cost_time_ms"`
	NewCostTimeMs     int    `json:"new_cost_time_ms"`
	GrayParam         string `json:"gray_param,omitempty"`
	OldSuccess        bool   `json:"old_success"`
	NewSuccess        bool   `json:"new_success"`
	OldErrorMessage   string `json:"old_error_message,omitempty"`
	NewErrorMessage   string `json:"new_error_message,omitempty"`
	OldRequestParams  string `json:"old_request_params,omitempty"`
	NewRequestParams  string `json:"new_request_params,omitempty"`
	MigrationStatus   int    `json:"migration_status"`
	GrayRules         string `json:"gray_rules,omitempty"`
	GrayHit           bool   `json:"gray_hit"`
	FallbackTriggered bool   `json:"fallback_triggered"`
}
