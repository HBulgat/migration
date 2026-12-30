package migration_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	migration "github.com/HBulgat/migration-sdk-go"
)

func TestAsyncDiffReporter_SendsPayloadAndNeverBlocks(t *testing.T) {
	var mu sync.Mutex
	var received []migration.DiffRequest
	var gotToken string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/diff" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var req migration.DiffRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		gotToken = r.Header.Get("X-Internal-Token")
		received = append(received, req)
		mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 200, "message": "success"})
	}))
	defer srv.Close()

	reporter := migration.NewAsyncDiffReporter(migration.DiffReporterConfig{
		Enable:         true,
		Address:        srv.URL,
		InternalToken:  "diff-tok",
		TimeoutSeconds: 5,
		QueueSize:      16,
		WorkerCount:    2,
	})

	reporter.ReportAsync(&migration.DiffRequest{
		MigrationKey: "order-query",
		OldJSON:      `{"a":1}`,
		NewJSON:      `{"a":2}`,
		OldSuccess:   true,
		NewSuccess:   true,
	})
	_ = reporter.Close()

	mu.Lock()
	defer mu.Unlock()
	if gotToken != "diff-tok" {
		t.Fatalf("expected X-Internal-Token 'diff-tok', got %q", gotToken)
	}
	if len(received) != 1 || received[0].MigrationKey != "order-query" {
		t.Fatalf("expected 1 received diff request, got %+v", received)
	}
	if reporter.DropCount() != 0 {
		t.Fatalf("expected 0 drops, got %d", reporter.DropCount())
	}
	_ = time.Second
}

func TestAsyncDiffReporter_ConcurrentReportAndCloseNeverPanics(t *testing.T) {
	reporter := migration.NewAsyncDiffReporter(migration.DiffReporterConfig{
		Enable:         true,
		Address:        "http://127.0.0.1:19998",
		TimeoutSeconds: 1,
		QueueSize:      64,
		WorkerCount:    2,
	})

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				reporter.ReportAsync(&migration.DiffRequest{MigrationKey: "race-test"})
			}
		}()
	}
	time.Sleep(2 * time.Millisecond)
	_ = reporter.Close()
	wg.Wait()
}
