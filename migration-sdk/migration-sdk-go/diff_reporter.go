package migration

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	defaultDiffQueueSize   = 16384
	defaultDiffWorkerCount = 4
)

// DiffReporter 定义异步向 Diff 服务上报比对请求的接口。
type DiffReporter interface {
	ReportAsync(req *DiffRequest)
	DropCount() int64
	Close() error
}

// AsyncDiffReporter 通过有界队列与后台工作协程实现无阻塞 Diff 上报。
type AsyncDiffReporter struct {
	enabled       bool
	baseURL       string
	internalToken string
	httpClient    *http.Client

	mu     sync.RWMutex
	closed bool
	queue  chan *DiffRequest
	drops  atomic.Int64
	wg     sync.WaitGroup
	once   sync.Once
}

// NewAsyncDiffReporter 创建异步 Diff 上报器并启动后台消费协程池。
func NewAsyncDiffReporter(cfg DiffReporterConfig) *AsyncDiffReporter {
	addr := strings.TrimRight(strings.TrimSpace(cfg.Address), "/")
	if addr == "" {
		addr = "http://localhost:8081"
	}
	timeout := time.Duration(cfg.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	queueSize := cfg.QueueSize
	if queueSize <= 0 {
		queueSize = defaultDiffQueueSize
	}
	workers := cfg.WorkerCount
	if workers <= 0 {
		workers = defaultDiffWorkerCount
	}

	transport := &http.Transport{
		MaxIdleConns:        128,
		MaxIdleConnsPerHost: 64,
		IdleConnTimeout:     60 * time.Second,
	}

	r := &AsyncDiffReporter{
		enabled:       cfg.Enable,
		baseURL:       addr,
		internalToken: cfg.InternalToken,
		httpClient:    &http.Client{Timeout: timeout, Transport: transport},
		queue:         make(chan *DiffRequest, queueSize),
	}
	if r.enabled {
		for i := 0; i < workers; i++ {
			r.wg.Add(1)
			go r.worker()
		}
	}
	return r
}

// ReportAsync 非阻塞入队 Diff 请求；队列满或已关闭时直接丢弃以保护业务主链路。
func (r *AsyncDiffReporter) ReportAsync(req *DiffRequest) {
	if !r.enabled || req == nil {
		return
	}
	r.mu.RLock()
	if r.closed {
		r.mu.RUnlock()
		return
	}
	select {
	case r.queue <- req:
	default:
		dropped := r.drops.Add(1)
		if dropped%100 == 1 {
			slog.Warn("migration diff queue full, dropping request", "total_dropped", dropped)
		}
	}
	r.mu.RUnlock()
}

// DropCount 返回因队列满被背压丢弃的累计请求数。
func (r *AsyncDiffReporter) DropCount() int64 {
	return r.drops.Load()
}

// Close 优雅停止上报队列并等待后台协程消费完成。
func (r *AsyncDiffReporter) Close() error {
	r.once.Do(func() {
		r.mu.Lock()
		r.closed = true
		close(r.queue)
		r.mu.Unlock()

		r.wg.Wait()
		r.httpClient.CloseIdleConnections()
	})
	return nil
}

func (r *AsyncDiffReporter) worker() {
	defer r.wg.Done()
	for req := range r.queue {
		r.send(req)
	}
}

func (r *AsyncDiffReporter) send(req *DiffRequest) {
	payload, err := json.Marshal(req)
	if err != nil {
		slog.Warn("marshal diff request failed", "migration_key", req.MigrationKey, "err", err)
		return
	}
	httpReq, err := http.NewRequest(http.MethodPost, r.baseURL+"/api/v1/diff", bytes.NewReader(payload))
	if err != nil {
		return
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if r.internalToken != "" {
		httpReq.Header.Set("X-Internal-Token", r.internalToken)
	}
	resp, err := r.httpClient.Do(httpReq)
	if err != nil {
		slog.Warn("send diff request failed", "migration_key", req.MigrationKey, "err", err)
		return
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	_ = resp.Body.Close()
}
