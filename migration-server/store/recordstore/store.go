package recordstore

import (
	"context"
	"time"

	"github.com/HBulgat/migration-server/model"
)

type ListFilter struct {
	MigrationKey string
	TraceID      string
	HasDiff      *bool
	StartTime    *time.Time
	EndTime      *time.Time
	Page         int
	PageSize     int
}

type PageResult struct {
	Total   int64
	Records []*model.DiffRecord
}

type Statistics struct {
	TotalCount     int64   `json:"total_count"`
	DiffCount      int64   `json:"diff_count"`
	DiffRate       float64 `json:"diff_rate"`
	AvgOldCostMs   float64 `json:"avg_old_cost_time_ms"`
	AvgNewCostMs   float64 `json:"avg_new_cost_time_ms"`
	AvgTotalCostMs float64 `json:"avg_total_cost_time_ms"`
}

// Store defines the public persistence boundary for diff_record.
type Store interface {
	Save(ctx context.Context, rec *model.DiffRecord) error
	SaveBatch(ctx context.Context, recs []*model.DiffRecord) error
	GetByID(ctx context.Context, id int64) (*model.DiffRecord, error)
	List(ctx context.Context, filter ListFilter) (*PageResult, error)
	Statistics(ctx context.Context, migrationKey string, start, end time.Time) (*Statistics, error)
	DeleteBefore(ctx context.Context, cutoff time.Time) (int64, error)
}
