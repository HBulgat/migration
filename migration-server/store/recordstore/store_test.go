package recordstore_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/recordstore"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func runRecordStoreContractTests(t *testing.T, newStore func(t *testing.T) recordstore.Store) {
	t.Helper()
	ctx := context.Background()

	t.Run("save get list statistics and delete before", func(t *testing.T) {
		s := newStore(t)

		baseTime := time.Now().Truncate(time.Second)
		oldTime := baseTime.Add(-48 * time.Hour)

		r1 := &model.DiffRecord{
			MigrationKey:  "order-query",
			TraceID:       "trace-1",
			OldResponse:   `{"a":1}`,
			NewResponse:   `{"a":2}`,
			DiffResults:   `[{"field_path":"a","old_value":"1","new_value":"2","diff_type":"MODIFY"}]`,
			HasDiff:       true,
			DiffType:      "MODIFY",
			OldCostTimeMs: 12,
			NewCostTimeMs: 15,
			TotalCostMs:   20,
			CreateTime:    oldTime,
		}
		if err := s.Save(ctx, r1); err != nil {
			t.Fatalf("Save failed: %v", err)
		}
		if r1.ID == 0 {
			t.Fatalf("expected auto-assigned ID > 0")
		}

		got, err := s.GetByID(ctx, r1.ID)
		if err != nil {
			t.Fatalf("GetByID failed: %v", err)
		}
		if got.MigrationKey != "order-query" || got.TraceID != "trace-1" || !got.HasDiff {
			t.Fatalf("unexpected record: %+v", got)
		}

		// SaveBatch inserts 2 more records at baseTime
		r2 := &model.DiffRecord{
			MigrationKey:  "order-query",
			TraceID:       "trace-2",
			HasDiff:       false,
			OldCostTimeMs: 10,
			NewCostTimeMs: 11,
			TotalCostMs:   12,
			CreateTime:    baseTime,
		}
		r3 := &model.DiffRecord{
			MigrationKey:  "user-query",
			TraceID:       "trace-3",
			HasDiff:       true,
			OldCostTimeMs: 8,
			NewCostTimeMs: 9,
			TotalCostMs:   10,
			CreateTime:    baseTime,
		}
		if err := s.SaveBatch(ctx, []*model.DiffRecord{r2, r3}); err != nil {
			t.Fatalf("SaveBatch failed: %v", err)
		}

		// List filtered by migration_key + has_diff
		hasDiffTrue := true
		page, err := s.List(ctx, recordstore.ListFilter{
			MigrationKey: "order-query",
			HasDiff:      &hasDiffTrue,
			Page:         1,
			PageSize:     10,
		})
		if err != nil {
			t.Fatalf("List failed: %v", err)
		}
		if page.Total != 1 || len(page.Records) != 1 || page.Records[0].TraceID != "trace-1" {
			t.Fatalf("unexpected filtered page: %+v", page)
		}

		// Statistics for order-query across full range
		stats, err := s.Statistics(ctx, "order-query", oldTime.Add(-time.Minute), baseTime.Add(time.Minute))
		if err != nil {
			t.Fatalf("Statistics failed: %v", err)
		}
		if stats.TotalCount != 2 || stats.DiffCount != 1 {
			t.Fatalf("unexpected statistics: %+v", stats)
		}

		// DeleteBefore cleans up records older than 24h
		deleted, err := s.DeleteBefore(ctx, baseTime.Add(-24*time.Hour))
		if err != nil {
			t.Fatalf("DeleteBefore failed: %v", err)
		}
		if deleted != 1 {
			t.Fatalf("expected 1 deleted record, got %d", deleted)
		}
		if _, err := s.GetByID(ctx, r1.ID); !errors.Is(err, model.ErrNotFound) {
			t.Fatalf("expected ErrNotFound after TTL cleanup, got %v", err)
		}
	})
}

func TestMemoryRecordStore_Contract(t *testing.T) {
	runRecordStoreContractTests(t, func(t *testing.T) recordstore.Store {
		return recordstore.NewMemoryStore()
	})
}

func TestMySQLRecordStore_Contract(t *testing.T) {
	dsn := os.Getenv("TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("TEST_MYSQL_DSN not set; skipping MySQL integration test")
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("connect mysql failed: %v", err)
	}
	s, err := recordstore.NewMySQLStore(db)
	if err != nil {
		t.Fatalf("NewMySQLStore failed: %v", err)
	}
	runRecordStoreContractTests(t, func(t *testing.T) recordstore.Store {
		if err := db.Exec("DELETE FROM diff_record").Error; err != nil {
			t.Fatalf("clean diff_record failed: %v", err)
		}
		return s
	})
}
