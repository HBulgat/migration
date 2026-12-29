package diff_test

import (
	"context"
	"testing"

	"github.com/HBulgat/migration-server/diff"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/HBulgat/migration-server/store/recordstore"
)

func TestService_NoDiffSamplingKeepsDiffsAndDropsCleanWhenRateZero(t *testing.T) {
	eng, err := diff.NewEngine()
	if err != nil {
		t.Fatalf("NewEngine failed: %v", err)
	}
	cfgStore := configstore.NewMemoryStore()
	recStore := recordstore.NewMemoryStore()
	svc := diff.NewService(eng, cfgStore, recStore, nil)
	svc.SetNoDiffSampleRate(0.0) // drop clean records, always keep diffs & errors

	ctx := context.Background()
	okTrue := true

	// Clean record -> should NOT be persisted when rate=0
	if _, err := svc.Execute(ctx, &diff.ExecuteRequest{
		MigrationKey: "k1",
		OldJSON:      `{"a":1}`,
		NewJSON:      `{"a":1}`,
		OldSuccess:   &okTrue,
		NewSuccess:   &okTrue,
	}); err != nil {
		t.Fatalf("Execute clean failed: %v", err)
	}

	// Diff record -> MUST always be persisted even when rate=0
	if _, err := svc.Execute(ctx, &diff.ExecuteRequest{
		MigrationKey: "k1",
		OldJSON:      `{"a":1}`,
		NewJSON:      `{"a":2}`,
		OldSuccess:   &okTrue,
		NewSuccess:   &okTrue,
	}); err != nil {
		t.Fatalf("Execute diff failed: %v", err)
	}

	page, err := recStore.List(ctx, recordstore.ListFilter{MigrationKey: "k1", Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if page.Total != 1 || !page.Records[0].HasDiff {
		t.Fatalf("expected only 1 diff record persisted, got total=%d records=%+v", page.Total, page.Records)
	}
}
