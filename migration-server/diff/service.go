package diff

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/HBulgat/migration-server/metrics"
	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/HBulgat/migration-server/store/recordstore"
	"github.com/HBulgat/migration-server/utils"
)

const (
	MaxMigrationKeyLength = 64
	MaxBatchSize          = 200
	MaxJSONPayloadLength  = 2 * 1024 * 1024
)

type ExecuteRequest struct {
	MigrationKey      string `json:"migration_key"`
	TraceID           string `json:"trace_id"`
	OldJSON           string `json:"old_json"`
	NewJSON           string `json:"new_json"`
	OldCostTimeMs     int    `json:"old_cost_time_ms"`
	NewCostTimeMs     int    `json:"new_cost_time_ms"`
	GrayParam         string `json:"gray_param"`
	OldSuccess        *bool  `json:"old_success"`
	NewSuccess        *bool  `json:"new_success"`
	OldErrorMessage   string `json:"old_error_message"`
	NewErrorMessage   string `json:"new_error_message"`
	OldRequestParams  string `json:"old_request_params"`
	NewRequestParams  string `json:"new_request_params"`
	MigrationStatus   *int   `json:"migration_status"`
	GrayRules         string `json:"gray_rules"`
	GrayHit           *bool  `json:"gray_hit"`
	FallbackTriggered *bool  `json:"fallback_triggered"`
}

// Service orchestrates rule loading, diff execution, persistence, and alert dispatch.
type Service struct {
	engine           *Engine
	configStore      configstore.Store
	recordStore      recordstore.Store
	alerts           *AlertDispatcher
	workers          int
	noDiffSampleRate float64
}

func NewService(engine *Engine, cfgStore configstore.Store, recStore recordstore.Store, alerts *AlertDispatcher) *Service {
	workers := runtime.NumCPU()
	if workers < 2 {
		workers = 2
	}
	return &Service{
		engine:           engine,
		configStore:      cfgStore,
		recordStore:      recStore,
		alerts:           alerts,
		workers:          workers,
		noDiffSampleRate: 1.0,
	}
}

// SetNoDiffSampleRate sets persistence sampling rate in [0, 1] for clean (no-diff, no-error) records.
// Records with diffs or invocation errors are always persisted.
func (s *Service) SetNoDiffSampleRate(rate float64) {
	if rate < 0 {
		rate = 0
	}
	if rate > 1 {
		rate = 1
	}
	s.noDiffSampleRate = rate
}

func (s *Service) shouldPersist(req *ExecuteRequest, res *Result) bool {
	if res.HasDiff {
		return true
	}
	if (req.OldSuccess != nil && !*req.OldSuccess) || (req.NewSuccess != nil && !*req.NewSuccess) {
		return true
	}
	if s.noDiffSampleRate >= 1.0 {
		return true
	}
	if s.noDiffSampleRate <= 0.0 {
		return false
	}
	return rand.Float64() < s.noDiffSampleRate
}

func (s *Service) Execute(ctx context.Context, req *ExecuteRequest) (*Result, error) {
	if err := validateExecuteRequest(req); err != nil {
		return nil, err
	}
	start := time.Now()
	rules, _ := s.configStore.ListDiffRules(ctx, req.MigrationKey)
	res, err := s.engine.Execute(req.OldJSON, req.NewJSON, rules)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", model.ErrInvalidParam, err)
	}
	metrics.DiffRequestsTotal.WithLabelValues(req.MigrationKey).Inc()
	metrics.DiffDurationSeconds.WithLabelValues(req.MigrationKey).Observe(time.Since(start).Seconds())
	if res.HasDiff {
		metrics.DiffHasDiffTotal.WithLabelValues(req.MigrationKey).Inc()
	}
	if s.shouldPersist(req, res) {
		rec := buildRecord(req, res)
		if err := s.recordStore.Save(ctx, rec); err != nil {
			return nil, err
		}
	}
	if s.alerts != nil {
		s.alerts.Dispatch(toAlertEvent(req), res)
	}
	return res, nil
}

func (s *Service) ExecuteBatch(ctx context.Context, reqs []*ExecuteRequest) ([]*Result, error) {
	if len(reqs) == 0 {
		return []*Result{}, nil
	}
	if len(reqs) > MaxBatchSize {
		return nil, fmt.Errorf("%w: batch size exceeds limit %d", model.ErrInvalidParam, MaxBatchSize)
	}

	results := make([]*Result, len(reqs))
	records := make([]*model.DiffRecord, len(reqs))
	errs := make([]error, len(reqs))

	sem := make(chan struct{}, s.workers)
	var wg sync.WaitGroup
	for i, req := range reqs {
		wg.Add(1)
		sem <- struct{}{}
		go func(idx int, r *ExecuteRequest) {
			defer wg.Done()
			defer func() { <-sem }()
			if err := validateExecuteRequest(r); err != nil {
				errs[idx] = err
				return
			}
			rules, _ := s.configStore.ListDiffRules(ctx, r.MigrationKey)
			res, err := s.engine.Execute(r.OldJSON, r.NewJSON, rules)
			if err != nil {
				errs[idx] = fmt.Errorf("%w: %v", model.ErrInvalidParam, err)
				return
			}
			results[idx] = res
			records[idx] = buildRecord(r, res)
		}(i, req)
	}
	wg.Wait()

	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}
	toSave := make([]*model.DiffRecord, 0, len(records))
	for i, rec := range records {
		if s.shouldPersist(reqs[i], results[i]) {
			toSave = append(toSave, rec)
		}
	}
	if len(toSave) > 0 {
		if err := s.recordStore.SaveBatch(ctx, toSave); err != nil {
			return nil, err
		}
	}
	if s.alerts != nil {
		for i, req := range reqs {
			s.alerts.Dispatch(toAlertEvent(req), results[i])
		}
	}
	return results, nil
}

func validateExecuteRequest(req *ExecuteRequest) error {
	if req == nil {
		return fmt.Errorf("%w: request is required", model.ErrInvalidParam)
	}
	if strings.TrimSpace(req.MigrationKey) == "" {
		return fmt.Errorf("%w: migration_key is required", model.ErrInvalidParam)
	}
	if len(req.MigrationKey) > MaxMigrationKeyLength {
		return fmt.Errorf("%w: migration_key is too long (max %d)", model.ErrInvalidParam, MaxMigrationKeyLength)
	}
	if strings.ContainsAny(req.MigrationKey, " \t\r\n") {
		return fmt.Errorf("%w: migration_key must not contain whitespace", model.ErrInvalidParam)
	}
	if len(req.OldJSON) > MaxJSONPayloadLength || len(req.NewJSON) > MaxJSONPayloadLength {
		return fmt.Errorf("%w: json payload exceeds max size", model.ErrInvalidParam)
	}
	if req.OldCostTimeMs < 0 || req.NewCostTimeMs < 0 {
		return fmt.Errorf("%w: cost_time_ms must be >= 0", model.ErrInvalidParam)
	}
	return nil
}

func buildRecord(req *ExecuteRequest, res *Result) *model.DiffRecord {
	diffJSON, _ := json.Marshal(res.Items)
	diffType := ""
	if len(res.Items) > 0 {
		diffType = string(res.Items[0].DiffType)
	}
	totalCost := req.OldCostTimeMs
	if req.NewCostTimeMs > totalCost {
		totalCost = req.NewCostTimeMs
	}
	traceID := strings.TrimSpace(req.TraceID)
	if traceID == "" {
		traceID = utils.NewID("tr")
	}
	return &model.DiffRecord{
		MigrationKey:      req.MigrationKey,
		TraceID:           traceID,
		OldResponse:       req.OldJSON,
		NewResponse:       req.NewJSON,
		DiffResults:       string(diffJSON),
		HasDiff:           res.HasDiff,
		DiffType:          diffType,
		GrayParam:         req.GrayParam,
		OldCostTimeMs:     req.OldCostTimeMs,
		NewCostTimeMs:     req.NewCostTimeMs,
		TotalCostMs:       totalCost,
		CreateTime:        time.Now(),
		OldSuccess:        req.OldSuccess,
		NewSuccess:        req.NewSuccess,
		OldErrorMessage:   req.OldErrorMessage,
		NewErrorMessage:   req.NewErrorMessage,
		OldRequestParams:  req.OldRequestParams,
		NewRequestParams:  req.NewRequestParams,
		MigrationStatus:   req.MigrationStatus,
		GrayRules:         req.GrayRules,
		GrayHit:           req.GrayHit,
		FallbackTriggered: req.FallbackTriggered,
	}
}

func toAlertEvent(req *ExecuteRequest) *AlertEvent {
	return &AlertEvent{
		MigrationKey:    req.MigrationKey,
		TraceID:         req.TraceID,
		OldSuccess:      req.OldSuccess,
		NewSuccess:      req.NewSuccess,
		OldErrorMessage: req.OldErrorMessage,
		NewErrorMessage: req.NewErrorMessage,
		OldCostTimeMs:   req.OldCostTimeMs,
		NewCostTimeMs:   req.NewCostTimeMs,
		MigrationStatus: req.MigrationStatus,
		GrayHit:         req.GrayHit,
	}
}

func IsInvalidParam(err error) bool {
	return errors.Is(err, model.ErrInvalidParam)
}
