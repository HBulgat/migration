package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/HBulgat/migration-server/model"
)

// TaskStore 定义迁移任务所需的最小存储接口。
type TaskStore interface {
	CreateTask(ctx context.Context, task *model.MigrationTask) error
	UpdateTask(ctx context.Context, task *model.MigrationTask) error
	GetTask(ctx context.Context, migrationKey string) (*model.MigrationTask, error)
	ListTasks(ctx context.Context) ([]*model.MigrationTask, error)
	DeleteTask(ctx context.Context, migrationKey string) error
}

// TaskService 封装迁移任务的校验、状态流转与检索用例，供 HTTP Admin 与 MCP 复用。
type TaskService struct {
	store TaskStore
}

// NewTaskService 创建迁移任务应用服务。
func NewTaskService(store TaskStore) *TaskService {
	return &TaskService{store: store}
}

// Create 创建迁移任务；未指定阶段时默认初始化为 1（OLD）。
func (s *TaskService) Create(ctx context.Context, key string, status model.MigrationTaskStatus, description string) (*model.MigrationTask, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, fmt.Errorf("%w: migration_key is required", model.ErrInvalidParam)
	}
	if status == 0 {
		status = model.StatusOld
	}
	if !status.IsValid() {
		return nil, fmt.Errorf("%w: invalid status (must be 1-7)", model.ErrInvalidParam)
	}
	task := &model.MigrationTask{
		MigrationKey: key,
		Status:       status,
		Description:  description,
	}
	if err := s.store.CreateTask(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

// Update 按需更新迁移任务的阶段与描述；nil 字段保持原值不变。
func (s *TaskService) Update(ctx context.Context, key string, status *model.MigrationTaskStatus, description *string) (*model.MigrationTask, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, fmt.Errorf("%w: migration_key is required", model.ErrInvalidParam)
	}
	existing, err := s.store.GetTask(ctx, key)
	if err != nil {
		return nil, err
	}
	if status != nil && *status != 0 {
		if !status.IsValid() {
			return nil, fmt.Errorf("%w: invalid status (must be 1-7)", model.ErrInvalidParam)
		}
		existing.Status = *status
	}
	if description != nil {
		existing.Description = *description
	}
	if err := s.store.UpdateTask(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// UpdateStatus 切换迁移任务的当前阶段（1-7）。
func (s *TaskService) UpdateStatus(ctx context.Context, key string, status model.MigrationTaskStatus) (*model.MigrationTask, error) {
	key = strings.TrimSpace(key)
	if key == "" || !status.IsValid() {
		return nil, fmt.Errorf("%w: valid migration_key and status (1-7) are required", model.ErrInvalidParam)
	}
	existing, err := s.store.GetTask(ctx, key)
	if err != nil {
		return nil, err
	}
	existing.Status = status
	if err := s.store.UpdateTask(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// Get 按 migration_key 查询单个迁移任务。
func (s *TaskService) Get(ctx context.Context, key string) (*model.MigrationTask, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, fmt.Errorf("%w: migration_key is required", model.ErrInvalidParam)
	}
	return s.store.GetTask(ctx, key)
}

// Delete 删除指定的迁移任务。
func (s *TaskService) Delete(ctx context.Context, key string) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return fmt.Errorf("%w: migration_key is required", model.ErrInvalidParam)
	}
	return s.store.DeleteTask(ctx, key)
}

// ListAll 返回全部迁移任务列表。
func (s *TaskService) ListAll(ctx context.Context) ([]*model.MigrationTask, error) {
	return s.store.ListTasks(ctx)
}

// ListFiltered 按关键词子串过滤迁移任务列表。
func (s *TaskService) ListFiltered(ctx context.Context, keyword string) ([]*model.MigrationTask, error) {
	tasks, err := s.store.ListTasks(ctx)
	if err != nil {
		return nil, err
	}
	kw := strings.TrimSpace(keyword)
	if kw == "" {
		return tasks, nil
	}
	filtered := make([]*model.MigrationTask, 0, len(tasks))
	for _, item := range tasks {
		if strings.Contains(item.MigrationKey, kw) {
			filtered = append(filtered, item)
		}
	}
	return filtered, nil
}
