package admin

import (
	"time"

	"github.com/HBulgat/migration-server/model"
)

// ChallengeResponse 定义登录挑战码响应体。
type ChallengeResponse struct {
	Nonce     string `json:"nonce"`
	ExpiresIn int    `json:"expires_in"`
}

// LoginResponse 定义管理员登录成功响应体。
type LoginResponse struct {
	Token       string `json:"token"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
}

// CurrentUserResponse 定义当前管理员信息响应体。
type CurrentUserResponse struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
}

// LoginRequest 定义非明文 Challenge-Response 登录请求体。
type LoginRequest struct {
	Username     string `json:"username" binding:"required"`
	Nonce        string `json:"nonce" binding:"required"`
	PasswordHash string `json:"password_hash" binding:"required"`
}

// CreateTaskRequest 定义创建迁移任务请求体。
type CreateTaskRequest struct {
	MigrationKey string                    `json:"migration_key" binding:"required"`
	Status       model.MigrationTaskStatus `json:"status"`
	Description  string                    `json:"description"`
}

// UpdateTaskRequest 定义更新迁移任务请求体。
type UpdateTaskRequest struct {
	MigrationKey string                     `json:"migration_key" binding:"required"`
	Status       *model.MigrationTaskStatus `json:"status"`
	Description  *string                    `json:"description"`
}

// UpdateTaskStatusRequest 定义切换迁移任务阶段请求体。
type UpdateTaskStatusRequest struct {
	MigrationKey string                    `json:"migration_key" binding:"required"`
	Status       model.MigrationTaskStatus `json:"status" binding:"required"`
}

// TaskKeyRequest 定义按 migration_key 查询或删除任务的请求体。
type TaskKeyRequest struct {
	MigrationKey string `json:"migration_key" binding:"required"`
}

// RuleEnableRequest 定义切换灰度/Diff/告警规则启用状态的请求体。
type RuleEnableRequest struct {
	MigrationKey string `json:"migration_key" binding:"required"`
	RuleID       string `json:"rule_id" binding:"required"`
	Enable       bool   `json:"enable"`
}

// RuleDeleteRequest 定义删除灰度/Diff/告警规则的请求体。
type RuleDeleteRequest struct {
	MigrationKey string `json:"migration_key" binding:"required"`
	RuleID       string `json:"rule_id" binding:"required"`
}

// AlertRuleListRequest 定义按任务查询告警规则列表的请求体。
type AlertRuleListRequest struct {
	MigrationKey string `json:"migration_key"`
}

// CreateSDKTokenRequest 定义签发线上服务 SDK 凭证的请求体。
type CreateSDKTokenRequest struct {
	Name        string     `json:"name" binding:"required"`
	Description string     `json:"description"`
	ExpiresAt   *time.Time `json:"expires_at"`
}

// SDKTokenEnableRequest 定义启停 SDK 凭证的请求体。
type SDKTokenEnableRequest struct {
	TokenID string `json:"token_id" binding:"required"`
	Enable  bool   `json:"enable"`
}

// SDKTokenDeleteRequest 定义删除 SDK 凭证的请求体。
type SDKTokenDeleteRequest struct {
	TokenID string `json:"token_id" binding:"required"`
}
