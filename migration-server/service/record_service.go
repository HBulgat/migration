package service

import (
	"context"
	"fmt"
	"time"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/recordstore"
)

// RecordReader 定义 Diff 记录查询所需的只读存储接口。
type RecordReader interface {
	GetByID(ctx context.Context, id int64) (*model.DiffRecord, error)
	List(ctx context.Context, filter recordstore.ListFilter) (*recordstore.PageResult, error)
	Statistics(ctx context.Context, migrationKey string, start, end time.Time) (*recordstore.Statistics, error)
}

// RecordService 封装 Diff 记录检索、详情与统计查询用例。
type RecordService struct {
	store RecordReader
}

// NewRecordService 创建 Diff 记录查询服务。
func NewRecordService(store RecordReader) *RecordService {
	return &RecordService{store: store}
}

// List 按条件分页查询 Diff 比对记录。
func (s *RecordService) List(ctx context.Context, filter recordstore.ListFilter) (*recordstore.PageResult, error) {
	return s.store.List(ctx, filter)
}

// Detail 按主键 ID 查询单条 Diff 记录详情。
func (s *RecordService) Detail(ctx context.Context, id int64) (*model.DiffRecord, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: valid id is required", model.ErrInvalidParam)
	}
	return s.store.GetByID(ctx, id)
}

// Statistics 按任务与时间范围汇总 Diff 统计指标。
func (s *RecordService) Statistics(ctx context.Context, migrationKey string, start, end time.Time) (*recordstore.Statistics, error) {
	return s.store.Statistics(ctx, migrationKey, start, end)
}
