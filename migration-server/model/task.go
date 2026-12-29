package model

import "time"

type MigrationTask struct {
	MigrationKey string              `json:"migration_key"`
	Status       MigrationTaskStatus `json:"status"`
	Description  string              `json:"description"`
	CreateTime   time.Time           `json:"create_time"`
	UpdateTime   time.Time           `json:"update_time"`
}
