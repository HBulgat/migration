package migration_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	migration "github.com/HBulgat/migration-sdk-go"
)

func TestCachedConfigClient_SingleflightAndHTTPContract(t *testing.T) {
	var taskHits atomic.Int32
	var grayHits atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Internal-Token") != "tok-123" {
			_ = json.NewEncoder(w).Encode(map[string]any{"code": 401, "message": "unauthorized"})
			return
		}
		switch r.URL.Path {
		case "/api/internal/sdk/migration_task/query":
			taskHits.Add(1)
			time.Sleep(20 * time.Millisecond)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code":    200,
				"message": "success",
				"data": map[string]any{
					"migration_key": "order-query",
					"status":        int(migration.StatusGoLiveGray),
				},
			})
		case "/api/internal/sdk/gray_rule/list":
			grayHits.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code":    200,
				"message": "success",
				"data": []map[string]any{
					{"rule_id": "gr-1", "migration_key": "order-query", "rule_type": "PERCENTAGE", "rule_value": "25", "enable": true},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	httpClient := migration.NewHTTPConfigClient(srv.URL, "tok-123", 5*time.Second)
	cached := migration.NewCachedConfigClient(httpClient, 60*time.Second)
	defer cached.Close()

	// 10 concurrent cold reads should coalesce into 1 HTTP call via singleflight
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			task, err := cached.GetTask("order-query")
			if err != nil || task == nil || task.Status != migration.StatusGoLiveGray {
				t.Errorf("unexpected task=%+v err=%v", task, err)
			}
		}()
	}
	wg.Wait()

	if got := taskHits.Load(); got != 1 {
		t.Fatalf("expected 1 HTTP call due to singleflight+cache, got %d", got)
	}

	rules, err := cached.GetGrayRules("order-query")
	if err != nil || len(rules) != 1 || rules[0].RuleValue != "25" {
		t.Fatalf("unexpected gray rules=%+v err=%v", rules, err)
	}
	if _, err := cached.GetGrayRules("order-query"); err != nil {
		t.Fatalf("second GetGrayRules failed: %v", err)
	}
	if got := grayHits.Load(); got != 1 {
		t.Fatalf("expected 1 HTTP gray call due to cache, got %d", got)
	}
}
