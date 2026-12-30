package alert_test

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/HBulgat/migration-server/alert"
	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/configstore"
)

type recordSender struct {
	mu    sync.Mutex
	calls []map[string]string
}

func (s *recordSender) Send(_ context.Context, _ *model.AlertRule, vars map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := make(map[string]string, len(vars))
	for k, v := range vars {
		cp[k] = v
	}
	s.calls = append(s.calls, cp)
	return nil
}

func (s *recordSender) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.calls)
}

// TestDispatcher_RateLimitErrorTriggerAndAsyncDrain 验证告警分发器的纯逻辑行为（不模拟任何外部服务）。
func TestDispatcher_RateLimitErrorTriggerAndAsyncDrain(t *testing.T) {
	ctx := context.Background()
	store := configstore.NewMemoryStore()
	_ = store.CreateAlertRule(ctx, &model.AlertRule{
		RuleID:       "ar-custom",
		MigrationKey: "order-query",
		Name:         "order alert",
		Enable:       true,
		Channel:      model.AlertChannelEmail,
		Receivers:    []string{"ops@example.com"},
	})

	dispatcher := alert.NewDispatcher(store, nil, 2, time.Minute)
	spy := &recordSender{}
	dispatcher.RegisterSender(model.AlertChannelEmail, spy)

	// 1. 无差异且新旧接口均成功时不触发
	okTrue := true
	dispatcher.DispatchSync(ctx, &alert.Event{
		MigrationKey: "order-query",
		TraceID:      "t-clean",
		HasDiff:      false,
		OldSuccess:   &okTrue,
		NewSuccess:   &okTrue,
	})
	if spy.count() != 0 {
		t.Fatalf("expected 0 alerts when clean, got %d", spy.count())
	}

	// 2. 无差异但新接口异常时触发（第 1 次通过限流）
	okFalse := false
	dispatcher.DispatchSync(ctx, &alert.Event{
		MigrationKey:    "order-query",
		TraceID:         "t-err",
		HasDiff:         false,
		OldSuccess:      &okTrue,
		NewSuccess:      &okFalse,
		NewErrorMessage: "timeout",
	})
	if spy.count() != 1 {
		t.Fatalf("expected 1 alert on new error, got %d", spy.count())
	}

	// 3. 异步入队 2 次差异事件，受阈值 2/min 限制仅再放行 1 次，Close 应优雅排空队列
	diffEv := &alert.Event{
		MigrationKey: "order-query",
		TraceID:      "t-diff",
		HasDiff:      true,
		DiffItems:    []model.DiffItem{{FieldPath: "price", DiffType: model.DiffTypeModify}},
		OldSuccess:   &okTrue,
		NewSuccess:   &okTrue,
	}
	dispatcher.Dispatch(diffEv)
	dispatcher.Dispatch(diffEv)
	dispatcher.Close()

	if spy.count() != 2 {
		t.Fatalf("expected 2 total alerts due to rate limit, got %d", spy.count())
	}
}

// TestRenderDefaultFeishuCard_DynamicTheme 验证默认飞书卡片为 interactive 类型并按严重度动态切换主题色。
func TestRenderDefaultFeishuCard_DynamicTheme(t *testing.T) {
	okTrue, okFalse := true, false
	stage := int(model.StatusValidationGray)
	grayHit := true
	oldVal, newVal := "99.00", "100.00"

	// 纯数据差异 + 配置 ConsoleURL -> 橙色卡片且带「查看 Diff 详情」按钮
	diffPayload, err := alert.RenderDefaultFeishuCard(&alert.Event{
		MigrationKey:    "order-detail-query",
		TraceID:         "tr-diff-001",
		HasDiff:         true,
		DiffItems:       []model.DiffItem{{FieldPath: "$.data.price", DiffType: model.DiffTypeModify, OldValue: &oldVal, NewValue: &newVal}},
		OldSuccess:      &okTrue,
		NewSuccess:      &okTrue,
		OldCostTimeMs:   18,
		NewCostTimeMs:   12,
		MigrationStatus: &stage,
		GrayHit:         &grayHit,
		ConsoleURL:      "https://migration.example.com/",
	})
	if err != nil {
		t.Fatalf("RenderDefaultFeishuCard(diff) failed: %v", err)
	}
	var diffCard map[string]any
	if err := json.Unmarshal(diffPayload, &diffCard); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if diffCard["msg_type"] != "interactive" {
		t.Fatalf("expected msg_type=interactive, got %v", diffCard["msg_type"])
	}
	header := diffCard["card"].(map[string]any)["header"].(map[string]any)
	if header["template"] != "orange" {
		t.Fatalf("expected orange header for data diff, got %v", header["template"])
	}
	expectedURL := "https://migration.example.com/diff-records?migration_key=order-detail-query\\u0026trace_id=tr-diff-001"
	if !strings.Contains(string(diffPayload), "VALIDATION_GRAY") || !strings.Contains(string(diffPayload), "```diff") || !strings.Contains(string(diffPayload), "$.data.price") {
		t.Fatalf("expected stage and json diff block in card payload: %s", string(diffPayload))
	}
	if !strings.Contains(string(diffPayload), `"tag":"action"`) || !strings.Contains(string(diffPayload), expectedURL) {
		t.Fatalf("expected action button with diff detail url %q in card payload: %s", expectedURL, string(diffPayload))
	}

	// 接口调用异常 + 未配置 ConsoleURL -> 红色卡片且不包含空 URL 按钮
	errPayload, err := alert.RenderDefaultFeishuCard(&alert.Event{
		MigrationKey:    "order-detail-query",
		TraceID:         "tr-err-002",
		HasDiff:         false,
		OldSuccess:      &okTrue,
		NewSuccess:      &okFalse,
		NewErrorMessage: "context deadline exceeded",
		OldCostTimeMs:   15,
		NewCostTimeMs:   5002,
		MigrationStatus: &stage,
	})
	if err != nil {
		t.Fatalf("RenderDefaultFeishuCard(error) failed: %v", err)
	}
	var errCard map[string]any
	_ = json.Unmarshal(errPayload, &errCard)
	errHeader := errCard["card"].(map[string]any)["header"].(map[string]any)
	if errHeader["template"] != "red" {
		t.Fatalf("expected red header for invocation error, got %v", errHeader["template"])
	}
	if strings.Contains(string(errPayload), `"tag":"action"`) {
		t.Fatalf("expected no action button when ConsoleURL is empty: %s", string(errPayload))
	}
}

// TestFeishuSender_RealWebhook 使用真实飞书 Webhook URL 验证默认交互卡片端到端推送。
func TestFeishuSender_RealWebhook(t *testing.T) {
	webhook := os.Getenv("TEST_FEISHU_WEBHOOK")
	if webhook == "" {
		t.Skip("TEST_FEISHU_WEBHOOK not set; skipping real Feishu webhook integration test")
	}

	ctx := context.Background()
	store := configstore.NewMemoryStore()
	_ = store.CreateAlertRule(ctx, &model.AlertRule{
		RuleID:       "ar-real-feishu",
		MigrationKey: "order-detail-query",
		Name:         "real-feishu-card",
		Enable:       true,
		Channel:      model.AlertChannelFeishu,
		Receivers:    []string{webhook},
	})

	consoleURL := os.Getenv("TEST_CONSOLE_URL")
	if consoleURL == "" {
		consoleURL = "https://bulgat-migration.onrender.com"
	}
	dispatcher := alert.NewDispatcher(store, nil, 10, time.Minute)
	dispatcher.SetConsoleURL(consoleURL)
	defer dispatcher.Close()

	okTrue, okFalse := true, false
	stageGray := int(model.StatusValidationGray)
	stageGoLive := int(model.StatusGoLiveAll)
	grayHit := true
	oldPrice, newPrice := "199.00", "209.00"
	oldStatus, newStatus := "PAID", "PENDING"

	// 1. 推送一张橙色「响应数据差异」告警卡片
	dispatcher.DispatchSync(ctx, &alert.Event{
		MigrationKey: "order-detail-query",
		TraceID:      "tr-card-diff-" + time.Now().Format("150405"),
		HasDiff:      true,
		DiffItems: []model.DiffItem{
			{FieldPath: "$.data.total_amount", DiffType: model.DiffTypeModify, OldValue: &oldPrice, NewValue: &newPrice},
			{FieldPath: "$.data.pay_status", DiffType: model.DiffTypeModify, OldValue: &oldStatus, NewValue: &newStatus},
		},
		OldSuccess:      &okTrue,
		NewSuccess:      &okTrue,
		OldCostTimeMs:   24,
		NewCostTimeMs:   15,
		MigrationStatus: &stageGray,
		GrayHit:         &grayHit,
	})

	// 2. 推送一张红色「接口调用异常」告警卡片
	dispatcher.DispatchSync(ctx, &alert.Event{
		MigrationKey:    "order-detail-query",
		TraceID:         "tr-card-err-" + time.Now().Format("150405"),
		HasDiff:         false,
		OldSuccess:      &okTrue,
		NewSuccess:      &okFalse,
		NewErrorMessage: "dial tcp 10.0.12.8:8080: i/o timeout",
		OldCostTimeMs:   19,
		NewCostTimeMs:   3005,
		MigrationStatus: &stageGoLive,
	})
}
