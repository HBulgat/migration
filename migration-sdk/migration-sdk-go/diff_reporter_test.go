package migration_test

import (
	"os"
	"sync"
	"testing"
	"time"

	migration "github.com/HBulgat/migration-sdk-go"
)

// TestAsyncDiffReporter_RealServer 直连真实 migration-server 验证异步 Diff 上报与优雅排空。
func TestAsyncDiffReporter_RealServer(t *testing.T) {
	addr := os.Getenv("TEST_SERVER_ADDR")
	token := os.Getenv("TEST_INTERNAL_TOKEN")
	key := os.Getenv("TEST_MIGRATION_KEY")
	if addr == "" || token == "" || key == "" {
		t.Skip("TEST_SERVER_ADDR / TEST_INTERNAL_TOKEN / TEST_MIGRATION_KEY not set; skipping real server test")
	}

	reporter := migration.NewAsyncDiffReporter(migration.DiffReporterConfig{
		Enable:         true,
		Address:        addr,
		InternalToken:  token,
		TimeoutSeconds: 5,
		QueueSize:      16,
		WorkerCount:    2,
	})

	reporter.ReportAsync(&migration.DiffRequest{
		MigrationKey: key,
		TraceID:      "sdk-real-trace-" + time.Now().Format("150405"),
		OldJSON:      `{"price":100,"currency":"CNY"}`,
		NewJSON:      `{"price":200,"currency":"CNY"}`,
		OldSuccess:   true,
		NewSuccess:   true,
	})
	if err := reporter.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	if reporter.DropCount() != 0 {
		t.Fatalf("expected 0 drops, got %d", reporter.DropCount())
	}
}

// TestAsyncDiffReporter_ConcurrentReportAndCloseNeverPanics 验证并发入队与关闭不发生数据竞争（关闭上报，不发网络请求）。
func TestAsyncDiffReporter_ConcurrentReportAndCloseNeverPanics(t *testing.T) {
	reporter := migration.NewAsyncDiffReporter(migration.DiffReporterConfig{
		Enable:      false,
		QueueSize:   64,
		WorkerCount: 2,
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
