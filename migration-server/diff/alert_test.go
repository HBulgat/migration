package diff_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/HBulgat/migration-server/diff"
	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/configstore"
)

func TestAlertDispatcher_SendsFeishuWebhookAndRateLimits(t *testing.T) {
	var mu sync.Mutex
	var payloads []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		payloads = append(payloads, string(body))
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	ctx := context.Background()
	store := configstore.NewMemoryStore()
	_ = store.CreateAlertTemplate(ctx, &model.AlertTemplate{
		TemplateKey: "tpl-feishu",
		Name:        "Feishu",
		Channel:     model.AlertChannelFeishu,
		Template:    `{"msg_type":"text","content":{"text":"key=${migrationKey} trace=${traceId} count=${diffItemCount}"}}`,
	})
	_ = store.CreateAlertRule(ctx, &model.AlertRule{
		RuleID:       "ar-1",
		MigrationKey: "order-query",
		Name:         "order alert",
		Enable:       true,
		Channel:      model.AlertChannelFeishu,
		TemplateKey:  "tpl-feishu",
		Receivers:    []string{srv.URL},
	})

	// Allow at most 2 alerts per migration_key within 1 minute
	dispatcher := diff.NewAlertDispatcher(store, srv.Client(), 2, time.Minute)
	defer dispatcher.Close()

	// No diff and both succeeded -> should not send
	okTrue := true
	dispatcher.DispatchSync(ctx, &diff.AlertEvent{
		MigrationKey: "order-query",
		TraceID:      "t-0",
		OldSuccess:   &okTrue,
		NewSuccess:   &okTrue,
	}, &diff.Result{HasDiff: false})

	mu.Lock()
	if len(payloads) != 0 {
		t.Fatalf("expected 0 alerts when no diff and no error, got %d", len(payloads))
	}
	mu.Unlock()

	// Send 3 diff events rapidly -> rate limiter allows 2, suppresses the 3rd
	ev := &diff.AlertEvent{
		MigrationKey: "order-query",
		TraceID:      "t-1",
		OldSuccess:   &okTrue,
		NewSuccess:   &okTrue,
	}
	res := &diff.Result{
		HasDiff: true,
		Items:   []model.DiffItem{{FieldPath: "price", DiffType: model.DiffTypeModify}},
	}
	for i := 0; i < 3; i++ {
		dispatcher.DispatchSync(ctx, ev, res)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(payloads) != 2 {
		t.Fatalf("expected 2 alerts due to rate limit, got %d", len(payloads))
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(payloads[0]), &parsed); err != nil {
		t.Fatalf("rendered webhook payload must be valid JSON, got %q: %v", payloads[0], err)
	}
	if !strings.Contains(payloads[0], "key=order-query trace=t-1 count=1") {
		t.Fatalf("unexpected rendered payload: %s", payloads[0])
	}
}
