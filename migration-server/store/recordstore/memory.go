package recordstore

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/HBulgat/migration-server/model"
)

type MemoryStore struct {
	mu      sync.RWMutex
	nextID  int64
	records map[int64]*model.DiffRecord
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		records: make(map[int64]*model.DiffRecord),
	}
}

func (m *MemoryStore) Save(_ context.Context, rec *model.DiffRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.nextID++
	cp := *rec
	cp.ID = m.nextID
	if cp.CreateTime.IsZero() {
		cp.CreateTime = time.Now()
	}
	rec.ID = cp.ID
	rec.CreateTime = cp.CreateTime
	m.records[cp.ID] = &cp
	return nil
}

func (m *MemoryStore) SaveBatch(ctx context.Context, recs []*model.DiffRecord) error {
	for _, rec := range recs {
		if err := m.Save(ctx, rec); err != nil {
			return err
		}
	}
	return nil
}

func (m *MemoryStore) GetByID(_ context.Context, id int64) (*model.DiffRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	r, ok := m.records[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	cp := *r
	return &cp, nil
}

func (m *MemoryStore) List(_ context.Context, filter ListFilter) (*PageResult, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	matched := make([]*model.DiffRecord, 0, len(m.records))
	for _, r := range m.records {
		if filter.MigrationKey != "" && r.MigrationKey != filter.MigrationKey {
			continue
		}
		if filter.TraceID != "" && r.TraceID != filter.TraceID {
			continue
		}
		if filter.HasDiff != nil && r.HasDiff != *filter.HasDiff {
			continue
		}
		if filter.StartTime != nil && r.CreateTime.Before(*filter.StartTime) {
			continue
		}
		if filter.EndTime != nil && r.CreateTime.After(*filter.EndTime) {
			continue
		}
		cp := *r
		matched = append(matched, &cp)
	}
	sort.Slice(matched, func(i, j int) bool {
		if !matched[i].CreateTime.Equal(matched[j].CreateTime) {
			return matched[i].CreateTime.After(matched[j].CreateTime)
		}
		return matched[i].ID > matched[j].ID
	})

	total := int64(len(matched))
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	start := (page - 1) * pageSize
	if start >= len(matched) {
		return &PageResult{Total: total, Records: []*model.DiffRecord{}}, nil
	}
	end := start + pageSize
	if end > len(matched) {
		end = len(matched)
	}
	return &PageResult{Total: total, Records: matched[start:end]}, nil
}

func (m *MemoryStore) Statistics(_ context.Context, migrationKey string, start, end time.Time) (*Statistics, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var stats Statistics
	var sumOld, sumNew, sumTotal int64
	for _, r := range m.records {
		if migrationKey != "" && r.MigrationKey != migrationKey {
			continue
		}
		if !start.IsZero() && r.CreateTime.Before(start) {
			continue
		}
		if !end.IsZero() && r.CreateTime.After(end) {
			continue
		}
		stats.TotalCount++
		if r.HasDiff {
			stats.DiffCount++
		}
		sumOld += int64(r.OldCostTimeMs)
		sumNew += int64(r.NewCostTimeMs)
		sumTotal += int64(r.TotalCostMs)
	}
	if stats.TotalCount > 0 {
		stats.DiffRate = float64(stats.DiffCount) / float64(stats.TotalCount)
		stats.AvgOldCostMs = float64(sumOld) / float64(stats.TotalCount)
		stats.AvgNewCostMs = float64(sumNew) / float64(stats.TotalCount)
		stats.AvgTotalCostMs = float64(sumTotal) / float64(stats.TotalCount)
	}
	return &stats, nil
}

func (m *MemoryStore) DeleteBefore(_ context.Context, cutoff time.Time) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var deleted int64
	for id, r := range m.records {
		if r.CreateTime.Before(cutoff) {
			delete(m.records, id)
			deleted++
		}
	}
	return deleted, nil
}
