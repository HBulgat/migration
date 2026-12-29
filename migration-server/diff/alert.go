package diff

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/HBulgat/migration-server/metrics"
	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/HBulgat/migration-server/utils"
)

const (
	defaultFeishuTemplate = `{"msg_type":"text","content":{"text":"迁移告警 [${migrationKey}]\nTraceID: ${traceId}\n差异项数: ${diffItemCount}\n旧接口: ${oldSuccess}\n新接口: ${newSuccess}\n异常汇总: ${errorSummary}"}}`
	defaultAlertQueueSize = 256
)

type AlertEvent struct {
	MigrationKey    string
	TraceID         string
	OldSuccess      *bool
	NewSuccess      *bool
	OldErrorMessage string
	NewErrorMessage string
	OldCostTimeMs   int
	NewCostTimeMs   int
	MigrationStatus *int
	GrayHit         *bool
}

type alertJob struct {
	event  *AlertEvent
	result *Result
}

// AlertDispatcher sends alerts when diff or invocation errors occur, with per-key sliding-window rate limiting.
type AlertDispatcher struct {
	store      configstore.Store
	httpClient *http.Client
	maxPerWin  int
	window     time.Duration

	rlMu    sync.Mutex
	buckets map[string][]time.Time

	jobs chan alertJob
	wg   sync.WaitGroup
	once sync.Once
}

func NewAlertDispatcher(store configstore.Store, httpClient *http.Client, maxPerWindow int, window time.Duration) *AlertDispatcher {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 5 * time.Second}
	}
	if maxPerWindow <= 0 {
		maxPerWindow = 10
	}
	if window <= 0 {
		window = time.Minute
	}
	d := &AlertDispatcher{
		store:      store,
		httpClient: httpClient,
		maxPerWin:  maxPerWindow,
		window:     window,
		buckets:    make(map[string][]time.Time),
		jobs:       make(chan alertJob, defaultAlertQueueSize),
	}
	for i := 0; i < 2; i++ {
		d.wg.Add(1)
		go d.worker()
	}
	return d
}

func (d *AlertDispatcher) worker() {
	defer d.wg.Done()
	for job := range d.jobs {
		d.DispatchSync(context.Background(), job.event, job.result)
	}
}

func (d *AlertDispatcher) Close() {
	d.once.Do(func() {
		close(d.jobs)
		d.wg.Wait()
	})
}

// Dispatch enqueues an alert asynchronously; drops if queue is full to protect hot paths.
func (d *AlertDispatcher) Dispatch(event *AlertEvent, result *Result) {
	if !shouldTriggerAlert(event, result) {
		return
	}
	select {
	case d.jobs <- alertJob{event: event, result: result}:
	default:
		metrics.AlertDroppedTotal.WithLabelValues(event.MigrationKey).Inc()
		slog.Warn("alert queue is full, dropping alert", "migration_key", event.MigrationKey)
	}
}

// DispatchSync evaluates rules, applies rate limit, renders template, and sends webhooks synchronously.
func (d *AlertDispatcher) DispatchSync(ctx context.Context, event *AlertEvent, result *Result) {
	if !shouldTriggerAlert(event, result) {
		return
	}
	if !d.allow(event.MigrationKey, time.Now()) {
		metrics.AlertSuppressedTotal.WithLabelValues(event.MigrationKey).Inc()
		slog.Debug("alert suppressed by rate limiter", "migration_key", event.MigrationKey)
		return
	}
	rules, err := d.store.ListAlertRules(ctx, event.MigrationKey)
	if err != nil || len(rules) == 0 {
		return
	}
	vars := buildTemplateVars(event, result)
	for _, rule := range rules {
		if rule == nil || !rule.Enable {
			continue
		}
		if rule.Channel != model.AlertChannelFeishu {
			slog.Warn("unsupported alert channel", "channel", rule.Channel, "rule", rule.Name)
			continue
		}
		d.sendFeishu(ctx, rule, vars)
		metrics.AlertSentTotal.WithLabelValues(event.MigrationKey, string(rule.Channel)).Inc()
	}
}

func shouldTriggerAlert(event *AlertEvent, result *Result) bool {
	if event == nil || result == nil {
		return false
	}
	if result.HasDiff {
		return true
	}
	if event.OldSuccess != nil && !*event.OldSuccess {
		return true
	}
	if event.NewSuccess != nil && !*event.NewSuccess {
		return true
	}
	return false
}

func (d *AlertDispatcher) allow(key string, now time.Time) bool {
	d.rlMu.Lock()
	defer d.rlMu.Unlock()

	cutoff := now.Add(-d.window)
	hist := d.buckets[key]
	kept := hist[:0]
	for _, ts := range hist {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	if len(kept) >= d.maxPerWin {
		d.buckets[key] = kept
		return false
	}
	d.buckets[key] = append(kept, now)
	return true
}

func (d *AlertDispatcher) sendFeishu(ctx context.Context, rule *model.AlertRule, vars map[string]string) {
	rawTpl := defaultFeishuTemplate
	if rule.TemplateKey != "" {
		if tpl, err := d.store.GetAlertTemplate(ctx, rule.TemplateKey); err == nil && tpl != nil && strings.TrimSpace(tpl.Template) != "" {
			rawTpl = tpl.Template
		}
	}

	payload, err := renderJSONTemplate(rawTpl, vars)
	if err != nil {
		slog.Warn("failed to render feishu template", "rule", rule.Name, "err", err)
		return
	}

	for _, webhook := range rule.Receivers {
		if strings.TrimSpace(webhook) == "" {
			continue
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhook, bytes.NewReader(payload))
		if err != nil {
			slog.Warn("invalid feishu webhook url", "rule", rule.Name, "err", err)
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := d.httpClient.Do(req)
		if err != nil {
			slog.Warn("feishu webhook request failed", "rule", rule.Name, "err", err)
			continue
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}
}

func renderJSONTemplate(raw string, vars map[string]string) ([]byte, error) {
	var node any
	if err := json.Unmarshal([]byte(raw), &node); err != nil {
		return nil, err
	}
	rendered := replaceStrings(node, vars)
	return json.Marshal(rendered)
}

func replaceStrings(node any, vars map[string]string) any {
	switch v := node.(type) {
	case string:
		out := v
		for k, val := range vars {
			out = strings.ReplaceAll(out, "${"+k+"}", val)
		}
		return out
	case map[string]any:
		res := make(map[string]any, len(v))
		for k, val := range v {
			res[k] = replaceStrings(val, vars)
		}
		return res
	case []any:
		res := make([]any, len(v))
		for i, val := range v {
			res[i] = replaceStrings(val, vars)
		}
		return res
	default:
		return node
	}
}

func buildTemplateVars(event *AlertEvent, result *Result) map[string]string {
	var details []string
	for _, it := range result.Items {
		ov, nv := "null", "null"
		if it.OldValue != nil {
			ov = utils.Truncate(*it.OldValue, 100)
		}
		if it.NewValue != nil {
			nv = utils.Truncate(*it.NewValue, 100)
		}
		details = append(details, fmt.Sprintf("%s [%s]: %s -> %s", it.FieldPath, it.DiffType, ov, nv))
	}
	diffDetails := "无差异明细"
	if len(details) > 0 {
		diffDetails = strings.Join(details, "\n")
	}

	errParts := []string{}
	if event.OldSuccess != nil && !*event.OldSuccess {
		errParts = append(errParts, "旧接口异常: "+event.OldErrorMessage)
	} else {
		errParts = append(errParts, "旧接口正常")
	}
	if event.NewSuccess != nil && !*event.NewSuccess {
		errParts = append(errParts, "新接口异常: "+event.NewErrorMessage)
	} else {
		errParts = append(errParts, "新接口正常")
	}

	return map[string]string{
		"migrationKey":    event.MigrationKey,
		"traceId":         event.TraceID,
		"hasDiff":         strconv.FormatBool(result.HasDiff),
		"diffItemCount":   strconv.Itoa(len(result.Items)),
		"diffDetails":     diffDetails,
		"oldSuccess":      formatBoolPtr(event.OldSuccess),
		"newSuccess":      formatBoolPtr(event.NewSuccess),
		"oldCostTimeMs":   strconv.Itoa(event.OldCostTimeMs),
		"newCostTimeMs":   strconv.Itoa(event.NewCostTimeMs),
		"migrationStatus": formatIntPtr(event.MigrationStatus),
		"grayHit":         formatBoolPtr(event.GrayHit),
		"errorSummary":    strings.Join(errParts, "; "),
	}
}

func formatBoolPtr(b *bool) string {
	if b == nil {
		return "N/A"
	}
	return strconv.FormatBool(*b)
}

func formatIntPtr(i *int) string {
	if i == nil {
		return "N/A"
	}
	return strconv.Itoa(*i)
}
