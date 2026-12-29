package recordstore

import (
	"context"
	"errors"
	"time"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/utils"
	"gorm.io/gorm"
)

type diffRecordRow struct {
	ID                int64     `gorm:"column:id;primaryKey;autoIncrement"`
	MigrationKey      string    `gorm:"column:migration_key;type:varchar(64);not null;index:idx_migration_key;index:idx_migration_key_create_time,priority:1"`
	TraceID           string    `gorm:"column:trace_id;type:varchar(64);index:idx_trace_id"`
	OldResponse       string    `gorm:"column:old_response;type:longtext"`
	NewResponse       string    `gorm:"column:new_response;type:longtext"`
	DiffResults       string    `gorm:"column:diff_results;type:longtext"`
	HasDiff           int8      `gorm:"column:has_diff;not null;default:0"`
	DiffType          string    `gorm:"column:diff_type;type:varchar(32)"`
	GrayParam         string    `gorm:"column:gray_param;type:varchar(512)"`
	OldCostTimeMs     int       `gorm:"column:old_cost_time_ms"`
	NewCostTimeMs     int       `gorm:"column:new_cost_time_ms"`
	TotalCostTimeMs   int       `gorm:"column:total_cost_time_ms"`
	CreateTime        time.Time `gorm:"column:create_time;not null;index:idx_create_time;index:idx_migration_key_create_time,priority:2"`
	OldSuccess        *int8     `gorm:"column:old_success"`
	NewSuccess        *int8     `gorm:"column:new_success"`
	OldErrorMessage   string    `gorm:"column:old_error_message;type:text"`
	NewErrorMessage   string    `gorm:"column:new_error_message;type:text"`
	OldRequestParams  string    `gorm:"column:old_request_params;type:longtext"`
	NewRequestParams  string    `gorm:"column:new_request_params;type:longtext"`
	MigrationStatus   *int      `gorm:"column:migration_status"`
	GrayRules         string    `gorm:"column:gray_rules;type:longtext"`
	GrayHit           *int8     `gorm:"column:gray_hit"`
	FallbackTriggered *int8     `gorm:"column:fallback_triggered"`
}

func (diffRecordRow) TableName() string { return "diff_record" }

// MySQLStore persists diff_record rows in MySQL with schema compatibility.
type MySQLStore struct {
	db *gorm.DB
}

func NewMySQLStore(db *gorm.DB) (*MySQLStore, error) {
	if err := db.AutoMigrate(&diffRecordRow{}); err != nil {
		return nil, err
	}
	return &MySQLStore{db: db}, nil
}

func (s *MySQLStore) Save(ctx context.Context, rec *model.DiffRecord) error {
	row := toRow(rec)
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		return err
	}
	rec.ID = row.ID
	rec.CreateTime = row.CreateTime
	return nil
}

func (s *MySQLStore) SaveBatch(ctx context.Context, recs []*model.DiffRecord) error {
	if len(recs) == 0 {
		return nil
	}
	rows := make([]diffRecordRow, len(recs))
	for i, rec := range recs {
		rows[i] = toRow(rec)
	}
	if err := s.db.WithContext(ctx).CreateInBatches(&rows, 100).Error; err != nil {
		return err
	}
	for i := range rows {
		recs[i].ID = rows[i].ID
		recs[i].CreateTime = rows[i].CreateTime
	}
	return nil
}

func (s *MySQLStore) GetByID(ctx context.Context, id int64) (*model.DiffRecord, error) {
	var row diffRecordRow
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	return fromRow(&row), nil
}

func (s *MySQLStore) List(ctx context.Context, filter ListFilter) (*PageResult, error) {
	q := s.db.WithContext(ctx).Model(&diffRecordRow{})
	if filter.MigrationKey != "" {
		q = q.Where("migration_key = ?", filter.MigrationKey)
	}
	if filter.TraceID != "" {
		q = q.Where("trace_id = ?", filter.TraceID)
	}
	if filter.HasDiff != nil {
		q = q.Where("has_diff = ?", utils.BoolToInt8(*filter.HasDiff))
	}
	if filter.StartTime != nil {
		q = q.Where("create_time >= ?", *filter.StartTime)
	}
	if filter.EndTime != nil {
		q = q.Where("create_time <= ?", *filter.EndTime)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}

	var rows []diffRecordRow
	if err := q.Order("create_time DESC, id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	records := make([]*model.DiffRecord, 0, len(rows))
	for i := range rows {
		records = append(records, fromRow(&rows[i]))
	}
	return &PageResult{Total: total, Records: records}, nil
}

func (s *MySQLStore) Statistics(ctx context.Context, migrationKey string, start, end time.Time) (*Statistics, error) {
	type aggRow struct {
		TotalCount     int64
		DiffCount      int64
		AvgOldCostMs   float64
		AvgNewCostMs   float64
		AvgTotalCostMs float64
	}
	q := s.db.WithContext(ctx).Model(&diffRecordRow{}).
		Select("COUNT(*) AS total_count, COALESCE(SUM(CASE WHEN has_diff = 1 THEN 1 ELSE 0 END), 0) AS diff_count, COALESCE(AVG(old_cost_time_ms), 0) AS avg_old_cost_ms, COALESCE(AVG(new_cost_time_ms), 0) AS avg_new_cost_ms, COALESCE(AVG(total_cost_time_ms), 0) AS avg_total_cost_ms")
	if migrationKey != "" {
		q = q.Where("migration_key = ?", migrationKey)
	}
	if !start.IsZero() {
		q = q.Where("create_time >= ?", start)
	}
	if !end.IsZero() {
		q = q.Where("create_time <= ?", end)
	}
	var agg aggRow
	if err := q.Scan(&agg).Error; err != nil {
		return nil, err
	}
	stats := &Statistics{
		TotalCount:     agg.TotalCount,
		DiffCount:      agg.DiffCount,
		AvgOldCostMs:   agg.AvgOldCostMs,
		AvgNewCostMs:   agg.AvgNewCostMs,
		AvgTotalCostMs: agg.AvgTotalCostMs,
	}
	if stats.TotalCount > 0 {
		stats.DiffRate = float64(stats.DiffCount) / float64(stats.TotalCount)
	}
	return stats, nil
}

func (s *MySQLStore) DeleteBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	res := s.db.WithContext(ctx).Where("create_time < ?", cutoff).Delete(&diffRecordRow{})
	return res.RowsAffected, res.Error
}

func toRow(rec *model.DiffRecord) diffRecordRow {
	ct := rec.CreateTime
	if ct.IsZero() {
		ct = time.Now()
	}
	return diffRecordRow{
		ID:                rec.ID,
		MigrationKey:      rec.MigrationKey,
		TraceID:           rec.TraceID,
		OldResponse:       rec.OldResponse,
		NewResponse:       rec.NewResponse,
		DiffResults:       rec.DiffResults,
		HasDiff:           utils.BoolToInt8(rec.HasDiff),
		DiffType:          rec.DiffType,
		GrayParam:         rec.GrayParam,
		OldCostTimeMs:     rec.OldCostTimeMs,
		NewCostTimeMs:     rec.NewCostTimeMs,
		TotalCostTimeMs:   rec.TotalCostMs,
		CreateTime:        ct,
		OldSuccess:        utils.BoolPtrToInt8Ptr(rec.OldSuccess),
		NewSuccess:        utils.BoolPtrToInt8Ptr(rec.NewSuccess),
		OldErrorMessage:   rec.OldErrorMessage,
		NewErrorMessage:   rec.NewErrorMessage,
		OldRequestParams:  rec.OldRequestParams,
		NewRequestParams:  rec.NewRequestParams,
		MigrationStatus:   rec.MigrationStatus,
		GrayRules:         rec.GrayRules,
		GrayHit:           utils.BoolPtrToInt8Ptr(rec.GrayHit),
		FallbackTriggered: utils.BoolPtrToInt8Ptr(rec.FallbackTriggered),
	}
}

func fromRow(row *diffRecordRow) *model.DiffRecord {
	return &model.DiffRecord{
		ID:                row.ID,
		MigrationKey:      row.MigrationKey,
		TraceID:           row.TraceID,
		OldResponse:       row.OldResponse,
		NewResponse:       row.NewResponse,
		DiffResults:       row.DiffResults,
		HasDiff:           row.HasDiff != 0,
		DiffType:          row.DiffType,
		GrayParam:         row.GrayParam,
		OldCostTimeMs:     row.OldCostTimeMs,
		NewCostTimeMs:     row.NewCostTimeMs,
		TotalCostMs:       row.TotalCostTimeMs,
		CreateTime:        row.CreateTime,
		OldSuccess:        utils.Int8PtrToBoolPtr(row.OldSuccess),
		NewSuccess:        utils.Int8PtrToBoolPtr(row.NewSuccess),
		OldErrorMessage:   row.OldErrorMessage,
		NewErrorMessage:   row.NewErrorMessage,
		OldRequestParams:  row.OldRequestParams,
		NewRequestParams:  row.NewRequestParams,
		MigrationStatus:   row.MigrationStatus,
		GrayRules:         row.GrayRules,
		GrayHit:           utils.Int8PtrToBoolPtr(row.GrayHit),
		FallbackTriggered: utils.Int8PtrToBoolPtr(row.FallbackTriggered),
	}
}
