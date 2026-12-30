package migration_test

import (
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	migration "github.com/HBulgat/migration-sdk-go"
)

type countingConfigClient struct {
	delegate migration.ConfigClient
	taskHits atomic.Int32
	grayHits atomic.Int32
}

func (c *countingConfigClient) GetTask(key string) (*migration.MigrationTask, error) {
	c.taskHits.Add(1)
	return c.delegate.GetTask(key)
}

func (c *countingConfigClient) GetGrayRules(key string) ([]migration.GrayRule, error) {
	c.grayHits.Add(1)
	return c.delegate.GetGrayRules(key)
}

func (c *countingConfigClient) Close() error {
	return c.delegate.Close()
}

// TestCachedConfigClient_RealServerSingleflight 直连真实 migration-server 验证配置拉取与 singleflight 缓存。
func TestCachedConfigClient_RealServerSingleflight(t *testing.T) {
	addr := os.Getenv("TEST_SERVER_ADDR")
	token := os.Getenv("TEST_INTERNAL_TOKEN")
	key := os.Getenv("TEST_MIGRATION_KEY")
	if addr == "" || token == "" || key == "" {
		t.Skip("TEST_SERVER_ADDR / TEST_INTERNAL_TOKEN / TEST_MIGRATION_KEY not set; skipping real server test")
	}

	httpClient := migration.NewHTTPConfigClient(addr, token, 5*time.Second)
	counter := &countingConfigClient{delegate: httpClient}
	cached := migration.NewCachedConfigClient(counter, 60*time.Second)
	defer cached.Close()

	// 10 个并发冷读应通过 singleflight + 缓存合并为 1 次真实 HTTP 请求
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			task, err := cached.GetTask(key)
			if err != nil || task == nil || task.MigrationKey != key {
				t.Errorf("unexpected task=%+v err=%v", task, err)
			}
		}()
	}
	wg.Wait()

	if got := counter.taskHits.Load(); got != 1 {
		t.Fatalf("expected 1 real HTTP call due to singleflight+cache, got %d", got)
	}

	rules, err := cached.GetGrayRules(key)
	if err != nil || len(rules) == 0 {
		t.Fatalf("expected gray rules from real server, got rules=%+v err=%v", rules, err)
	}
	if _, err := cached.GetGrayRules(key); err != nil {
		t.Fatalf("second GetGrayRules failed: %v", err)
	}
	if got := counter.grayHits.Load(); got != 1 {
		t.Fatalf("expected 1 real HTTP gray call due to cache, got %d", got)
	}
}
