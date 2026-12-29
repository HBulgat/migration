package configstore

import (
	"context"

	"github.com/HBulgat/migration-server/model"
)

// Store defines the public persistence boundary for migration configuration.
type Store interface {
	// MigrationTask
	CreateTask(ctx context.Context, task *model.MigrationTask) error
	UpdateTask(ctx context.Context, task *model.MigrationTask) error
	GetTask(ctx context.Context, migrationKey string) (*model.MigrationTask, error)
	ListTasks(ctx context.Context) ([]*model.MigrationTask, error)
	DeleteTask(ctx context.Context, migrationKey string) error

	// GrayRule
	CreateGrayRule(ctx context.Context, rule *model.GrayRule) error
	UpdateGrayRule(ctx context.Context, rule *model.GrayRule) error
	ListGrayRules(ctx context.Context, migrationKey string) ([]*model.GrayRule, error)
	DeleteGrayRule(ctx context.Context, migrationKey, ruleID string) error

	// DiffRule
	CreateDiffRule(ctx context.Context, rule *model.DiffRule) error
	UpdateDiffRule(ctx context.Context, rule *model.DiffRule) error
	ListDiffRules(ctx context.Context, migrationKey string) ([]*model.DiffRule, error)
	DeleteDiffRule(ctx context.Context, migrationKey, ruleID string) error

	// AlertRule
	CreateAlertRule(ctx context.Context, rule *model.AlertRule) error
	UpdateAlertRule(ctx context.Context, rule *model.AlertRule) error
	ListAlertRules(ctx context.Context, migrationKey string) ([]*model.AlertRule, error)
	DeleteAlertRule(ctx context.Context, migrationKey, ruleID string) error

	// AlertTemplate
	CreateAlertTemplate(ctx context.Context, tpl *model.AlertTemplate) error
	UpdateAlertTemplate(ctx context.Context, tpl *model.AlertTemplate) error
	GetAlertTemplate(ctx context.Context, templateKey string) (*model.AlertTemplate, error)
	ListAlertTemplates(ctx context.Context) ([]*model.AlertTemplate, error)
}
