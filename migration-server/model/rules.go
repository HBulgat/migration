package model

import "time"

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
	CreateTime   time.Time    `json:"create_time"`
	UpdateTime   time.Time    `json:"update_time"`
}

type DiffRuleType string

const (
	DiffRuleIgnore    DiffRuleType = "IGNORE"
	DiffRuleTolerance DiffRuleType = "TOLERANCE"
	DiffRuleScript    DiffRuleType = "SCRIPT"
	DiffRuleSort      DiffRuleType = "SORT"
)

type DiffRule struct {
	RuleID       string       `json:"rule_id"`
	MigrationKey string       `json:"migration_key"`
	RuleType     DiffRuleType `json:"rule_type"`
	FieldPath    string       `json:"field_path"`
	RuleValue    string       `json:"rule_value"`
	Enable       bool         `json:"enable"`
	Weight       int          `json:"weight"`
	CreateTime   time.Time    `json:"create_time"`
	UpdateTime   time.Time    `json:"update_time"`
}

type AlertChannel string

const (
	AlertChannelFeishu AlertChannel = "FEISHU"
	AlertChannelEmail  AlertChannel = "EMAIL"
)

type AlertRule struct {
	RuleID       string       `json:"rule_id"`
	MigrationKey string       `json:"migration_key"`
	Name         string       `json:"name"`
	Enable       bool         `json:"enable"`
	Channel      AlertChannel `json:"channel"`
	TemplateKey  string       `json:"template_key"`
	Receivers    []string     `json:"receivers"`
	CreateTime   time.Time    `json:"create_time"`
	UpdateTime   time.Time    `json:"update_time"`
}

type AlertTemplate struct {
	TemplateKey string       `json:"template_key"`
	Name        string       `json:"name"`
	Channel     AlertChannel `json:"channel"`
	Template    string       `json:"template"`
	CreateTime  time.Time    `json:"create_time"`
	UpdateTime  time.Time    `json:"update_time"`
}
