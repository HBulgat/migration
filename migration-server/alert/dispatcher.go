package alert

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/HBulgat/migration-server/metrics"
	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/utils"
)

const defaultAlertQueueSize = 256

// ConfigReader 定义告警分发器所需的最小只读存储接口。
type ConfigReader interface {
	ListAlertRules(ctx context.Context, migrationKey string) ([]*model.AlertRule, error)
	GetAlertTemplate(ctx context.Context, templateKey string) (*model.AlertTemplate, error)
}

// Sender 定义单渠道告警发送接口，支持按通道插拔扩展（如飞书、邮件、Webhook 等）。
type Sender interface {
	Send(ctx context.Context, rule *model.AlertRule, vars map[string]string) error
}

// Event 描述一次触发告警评估的比对与调用结果快照。
type Event struct {
	MigrationKey    string
	TraceID         string
	HasDiff         bool
	DiffItems       []model.DiffItem
	OldSuccess      *bool
	NewSuccess      *bool
	OldErrorMessage string
	NewErrorMessage string
	OldCostTimeMs   int
	NewCostTimeMs   int
	MigrationStatus *int
	GrayHit         *bool
	ConsoleURL      string
}

// Dispatcher 在出现差异或接口调用异常时异步分发告警，并按任务维度执行滑动窗口限流。
type Dispatcher struct {
	store      ConfigReader
	maxPerWin  int
	window     time.Duration
	consoleURL string

	senderMu sync.RWMutex
	senders  map[model.AlertChannel]Sender

	rlMu    sync.Mutex
	buckets map[string][]time.Time

	jobs chan *Event
	wg   sync.WaitGroup
	once sync.Once
}

// NewDispatcher 创建告警分发器并默认注册飞书通道发送器。
func NewDispatcher(store ConfigReader, httpClient *http.Client, maxPerWindow int, window time.Duration) *Dispatcher {
	if maxPerWindow <= 0 {
		maxPerWindow = 10
	}
	if window <= 0 {
		window = time.Minute
	}
	d := &Dispatcher{
		store:     store,
		maxPerWin: maxPerWindow,
		window:    window,
		senders: map[model.AlertChannel]Sender{
			model.AlertChannelFeishu: NewFeishuSender(store, httpClient),
		},
		buckets: make(map[string][]time.Time),
		jobs:    make(chan *Event, defaultAlertQueueSize),
	}
	for i := 0; i < 2; i++ {
		d.wg.Add(1)
		go d.worker()
	}
	return d
}

// SetConsoleURL 设置管理台根地址（如 https://migration.example.com），用于生成告警卡片跳转链接。
func (d *Dispatcher) SetConsoleURL(baseURL string) {
	d.consoleURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
}

// RegisterSender 为指定告警渠道注册或替换发送器实现。
func (d *Dispatcher) RegisterSender(channel model.AlertChannel, sender Sender) {
	if sender == nil {
		return
	}
	d.senderMu.Lock()
	d.senders[channel] = sender
	d.senderMu.Unlock()
}

func (d *Dispatcher) getSender(channel model.AlertChannel) (Sender, bool) {
	d.senderMu.RLock()
	s, ok := d.senders[channel]
	d.senderMu.RUnlock()
	return s, ok
}

func (d *Dispatcher) worker() {
	defer d.wg.Done()
	for event := range d.jobs {
		d.DispatchSync(context.Background(), event)
	}
}

// Close 优雅关闭告警队列并等待后台消费协程退出。
func (d *Dispatcher) Close() {
	d.once.Do(func() {
		close(d.jobs)
		d.wg.Wait()
	})
}

// Dispatch 将告警事件异步入队；队列满时直接丢弃以保护业务主链路。
func (d *Dispatcher) Dispatch(event *Event) {
	if !shouldTriggerAlert(event) {
		return
	}
	select {
	case d.jobs <- event:
	default:
		metrics.AlertDroppedTotal.WithLabelValues(event.MigrationKey).Inc()
		slog.Warn("alert queue is full, dropping alert", "migration_key", event.MigrationKey)
	}
}

// DispatchSync 同步执行告警规则评估、限流检查、模板渲染与渠道发送。
func (d *Dispatcher) DispatchSync(ctx context.Context, event *Event) {
	if !shouldTriggerAlert(event) {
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
	if event.ConsoleURL == "" && d.consoleURL != "" {
		cp := *event
		cp.ConsoleURL = d.consoleURL
		event = &cp
	}
	vars := buildTemplateVars(event)
	for _, rule := range rules {
		if rule == nil || !rule.Enable {
			continue
		}
		sender, ok := d.getSender(rule.Channel)
		if !ok {
			slog.Warn("unsupported alert channel", "channel", rule.Channel, "rule", rule.Name)
			continue
		}
		if err := sender.Send(ctx, rule, vars); err != nil {
			slog.Warn("alert channel send failed", "channel", rule.Channel, "rule", rule.Name, "err", err)
		}
		metrics.AlertSentTotal.WithLabelValues(event.MigrationKey, string(rule.Channel)).Inc()
	}
}

func shouldTriggerAlert(event *Event) bool {
	if event == nil {
		return false
	}
	if event.HasDiff {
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

func (d *Dispatcher) allow(key string, now time.Time) bool {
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

func buildTemplateVars(event *Event) map[string]string {
	const maxDiffPreview = 8
	var details []string
	for i, it := range event.DiffItems {
		if i >= maxDiffPreview {
			details = append(details, fmt.Sprintf("// ... 共 %d 项差异，仅展示前 %d 项", len(event.DiffItems), maxDiffPreview))
			break
		}
		ov, nv := "null", "null"
		if it.OldValue != nil {
			ov = formatJSONValue(*it.OldValue)
		}
		if it.NewValue != nil {
			nv = formatJSONValue(*it.NewValue)
		}
		switch it.DiffType {
		case model.DiffTypeAdd:
			details = append(details, fmt.Sprintf("+ %q: %s", it.FieldPath, nv))
		case model.DiffTypeRemove:
			details = append(details, fmt.Sprintf("- %q: %s", it.FieldPath, ov))
		default:
			details = append(details, fmt.Sprintf("- %q: %s\n+ %q: %s", it.FieldPath, ov, it.FieldPath, nv))
		}
	}
	diffDetails := "无数据差异"
	if len(details) > 0 {
		diffDetails = "```diff\n" + strings.Join(details, "\n") + "\n```"
	}

	hasError := false
	errParts := []string{}
	oldStatusLabel := "✅ 正常"
	if event.OldSuccess != nil && !*event.OldSuccess {
		hasError = true
		oldStatusLabel = "❌ 异常"
		errParts = append(errParts, "旧接口异常: "+utils.Truncate(event.OldErrorMessage, 120))
	} else if event.OldSuccess == nil {
		oldStatusLabel = "➖ 未知"
	} else {
		errParts = append(errParts, "旧接口正常")
	}

	newStatusLabel := "✅ 正常"
	if event.NewSuccess != nil && !*event.NewSuccess {
		hasError = true
		newStatusLabel = "❌ 异常"
		errParts = append(errParts, "新接口异常: "+utils.Truncate(event.NewErrorMessage, 120))
	} else if event.NewSuccess == nil {
		newStatusLabel = "➖ 未知"
	} else {
		errParts = append(errParts, "新接口正常")
	}

	alertTheme := "orange"
	alertLevel := "🟠 响应数据存在差异"
	if hasError && event.HasDiff {
		alertTheme = "red"
		alertLevel = "🔴 接口异常且数据存在差异"
	} else if hasError {
		alertTheme = "red"
		alertLevel = "🔴 接口调用异常"
	}

	grayHitLabel := "➖ 未启用/未上报"
	if event.GrayHit != nil {
		if *event.GrayHit {
			grayHitLabel = "🎯 命中灰度"
		} else {
			grayHitLabel = "⚪ 未命中灰度"
		}
	}

	consoleBase := strings.TrimRight(strings.TrimSpace(event.ConsoleURL), "/")
	diffDetailURL := ""
	if consoleBase != "" {
		q := url.Values{}
		if event.MigrationKey != "" {
			q.Set("migration_key", event.MigrationKey)
		}
		if event.TraceID != "" {
			q.Set("trace_id", event.TraceID)
		}
		diffDetailURL = consoleBase + "/diff-records"
		if enc := q.Encode(); enc != "" {
			diffDetailURL += "?" + enc
		}
	}

	return map[string]string{
		"migrationKey":    event.MigrationKey,
		"traceId":         event.TraceID,
		"hasDiff":         strconv.FormatBool(event.HasDiff),
		"diffItemCount":   strconv.Itoa(len(event.DiffItems)),
		"diffDetails":     diffDetails,
		"oldSuccess":      formatBoolPtr(event.OldSuccess),
		"newSuccess":      formatBoolPtr(event.NewSuccess),
		"oldCostTimeMs":   strconv.Itoa(event.OldCostTimeMs),
		"newCostTimeMs":   strconv.Itoa(event.NewCostTimeMs),
		"migrationStatus": formatIntPtr(event.MigrationStatus),
		"grayHit":         formatBoolPtr(event.GrayHit),
		"errorSummary":    strings.Join(errParts, "；"),
		"alertTheme":      alertTheme,
		"alertLevel":      alertLevel,
		"alertTime":       time.Now().Format("2006-01-02 15:04:05"),
		"stageLabel":      formatStageLabel(event.MigrationStatus),
		"oldStatusLabel":  oldStatusLabel,
		"newStatusLabel":  newStatusLabel,
		"grayHitLabel":    grayHitLabel,
		"consoleUrl":      consoleBase,
		"diffDetailUrl":   diffDetailURL,
	}
}

func formatJSONValue(raw string) string {
	trimmed := strings.TrimSpace(utils.Truncate(raw, 80))
	if trimmed == "" {
		return `""`
	}
	if trimmed == "true" || trimmed == "false" || trimmed == "null" {
		return trimmed
	}
	if _, err := strconv.ParseFloat(trimmed, 64); err == nil {
		return trimmed
	}
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") || strings.HasPrefix(trimmed, `"`) {
		return trimmed
	}
	return fmt.Sprintf("%q", trimmed)
}

func formatStageLabel(i *int) string {
	if i == nil {
		return "N/A"
	}
	names := map[int]string{
		1: "OLD",
		2: "VALIDATION_GRAY",
		3: "VALIDATION_ALL",
		4: "GO_LIVE_GRAY",
		5: "GO_LIVE_ALL",
		6: "DECOMMISSIONING_GRAY",
		7: "DECOMMISSIONING_ALL",
	}
	if name, ok := names[*i]; ok {
		return fmt.Sprintf("%d · %s", *i, name)
	}
	return strconv.Itoa(*i)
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
