package migration_test

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	migration "github.com/HBulgat/migration-sdk-go"
)

type stubConfigClient struct {
	status migration.TaskStatus
	rules  []migration.GrayRule
	err    error
}

func (s *stubConfigClient) GetTask(_ string) (*migration.MigrationTask, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &migration.MigrationTask{MigrationKey: "k", Status: s.status}, nil
}

func (s *stubConfigClient) GetGrayRules(_ string) ([]migration.GrayRule, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.rules, nil
}

func (s *stubConfigClient) Close() error { return nil }

type recordingReporter struct {
	mu   sync.Mutex
	reqs []*migration.DiffRequest
	done chan struct{}
}

func newRecordingReporter() *recordingReporter {
	return &recordingReporter{done: make(chan struct{}, 16)}
}

func (r *recordingReporter) ReportAsync(req *migration.DiffRequest) {
	r.mu.Lock()
	r.reqs = append(r.reqs, req)
	r.mu.Unlock()
	select {
	case r.done <- struct{}{}:
	default:
	}
}

func (r *recordingReporter) DropCount() int64 { return 0 }
func (r *recordingReporter) Close() error     { return nil }

func (r *recordingReporter) waitCount(t *testing.T, expected int) {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		r.mu.Lock()
		n := len(r.reqs)
		r.mu.Unlock()
		if n >= expected {
			return
		}
		select {
		case <-r.done:
		case <-deadline:
			t.Fatalf("timed out waiting for %d diff reports, got %d", expected, n)
		}
	}
}

func TestClient_SevenStageRouting(t *testing.T) {
	tests := []struct {
		name       string
		status     migration.TaskStatus
		grayRules  []migration.GrayRule
		wantResult string
		wantDiff   bool
	}{
		{
			name:       "1 OLD returns old without diff",
			status:     migration.StatusOld,
			wantResult: "old",
			wantDiff:   false,
		},
		{
			name:       "2 VALIDATION_GRAY hit returns old with diff",
			status:     migration.StatusValidationGray,
			grayRules:  []migration.GrayRule{{RuleType: migration.GrayRuleWhitelist, RuleValue: `["u1"]`, Enable: true}},
			wantResult: "old",
			wantDiff:   true,
		},
		{
			name:       "2 VALIDATION_GRAY miss returns old without diff",
			status:     migration.StatusValidationGray,
			grayRules:  []migration.GrayRule{{RuleType: migration.GrayRuleWhitelist, RuleValue: `["u2"]`, Enable: true}},
			wantResult: "old",
			wantDiff:   false,
		},
		{
			name:       "3 VALIDATION_ALL returns old with diff",
			status:     migration.StatusValidationAll,
			wantResult: "old",
			wantDiff:   true,
		},
		{
			name:       "4 GO_LIVE_GRAY hit returns new without diff",
			status:     migration.StatusGoLiveGray,
			grayRules:  []migration.GrayRule{{RuleType: migration.GrayRuleWhitelist, RuleValue: `["u1"]`, Enable: true}},
			wantResult: "new",
			wantDiff:   false,
		},
		{
			name:       "4 GO_LIVE_GRAY miss returns old with diff",
			status:     migration.StatusGoLiveGray,
			grayRules:  []migration.GrayRule{{RuleType: migration.GrayRuleWhitelist, RuleValue: `["u2"]`, Enable: true}},
			wantResult: "old",
			wantDiff:   true,
		},
		{
			name:       "5 GO_LIVE_ALL returns new with diff",
			status:     migration.StatusGoLiveAll,
			wantResult: "new",
			wantDiff:   true,
		},
		{
			name:       "6 DECOMMISSIONING_GRAY hit returns new without diff",
			status:     migration.StatusDecommissioningGray,
			grayRules:  []migration.GrayRule{{RuleType: migration.GrayRuleWhitelist, RuleValue: `["u1"]`, Enable: true}},
			wantResult: "new",
			wantDiff:   false,
		},
		{
			name:       "6 DECOMMISSIONING_GRAY miss returns new with diff",
			status:     migration.StatusDecommissioningGray,
			grayRules:  []migration.GrayRule{{RuleType: migration.GrayRuleWhitelist, RuleValue: `["u2"]`, Enable: true}},
			wantResult: "new",
			wantDiff:   true,
		},
		{
			name:       "7 DECOMMISSIONING_ALL returns new without diff",
			status:     migration.StatusDecommissioningAll,
			wantResult: "new",
			wantDiff:   false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rep := newRecordingReporter()
			c := migration.NewClientWithDeps(
				&stubConfigClient{status: tc.status, rules: tc.grayRules},
				rep,
				migration.NewDefaultGrayMatcher(),
				2*time.Second,
			)
			fn := c.Wrap(
				"k",
				func(args ...any) map[string]any { return map[string]any{"userId": "u1"} },
				nil,
				func(args ...any) (any, error) { return "old", nil },
				func(args ...any) (any, error) { return "new", nil },
				nil,
			)
			res, err := fn("arg1")
			if err != nil {
				t.Fatalf("wrapped call failed: %v", err)
			}
			if res != tc.wantResult {
				t.Fatalf("expected %q, got %v", tc.wantResult, res)
			}
			if tc.wantDiff {
				rep.waitCount(t, 1)
			} else {
				time.Sleep(30 * time.Millisecond)
				rep.mu.Lock()
				n := len(rep.reqs)
				rep.mu.Unlock()
				if n != 0 {
					t.Fatalf("expected 0 diff reports, got %d", n)
				}
			}
		})
	}
}

func TestClient_GoLiveAllReusesAsyncOldResultOnNewFailure(t *testing.T) {
	var oldCalls atomic.Int32
	rep := newRecordingReporter()
	c := migration.NewClientWithDeps(
		&stubConfigClient{status: migration.StatusGoLiveAll},
		rep,
		migration.NewDefaultGrayMatcher(),
		2*time.Second,
	)

	fn := c.Wrap(
		"k",
		nil,
		nil,
		func(args ...any) (any, error) {
			oldCalls.Add(1)
			return "old-ok", nil
		},
		func(args ...any) (any, error) {
			return nil, errors.New("new boom")
		},
		nil, // default fallback -> reuses async old call instead of invoking old twice
	)

	res, err := fn()
	if err != nil || res != "old-ok" {
		t.Fatalf("expected fallback to 'old-ok', got res=%v err=%v", res, err)
	}
	rep.waitCount(t, 1)
	if got := oldCalls.Load(); got != 1 {
		t.Fatalf("expected old to be called exactly once (reused), got %d", got)
	}
}

func TestClient_WrapTyped(t *testing.T) {
	c := migration.NewClientWithDeps(
		&stubConfigClient{status: migration.StatusDecommissioningAll},
		newRecordingReporter(),
		migration.NewDefaultGrayMatcher(),
		2*time.Second,
	)
	wrapped := migration.WrapTyped[string, string](
		c,
		"k",
		nil,
		nil,
		func(req string) (string, error) { return "old:" + req, nil },
		func(req string) (string, error) { return "new:" + req, nil },
		nil,
	)
	out, err := wrapped("42")
	if err != nil || out != "new:42" {
		t.Fatalf("expected 'new:42', got out=%q err=%v", out, err)
	}
}

func TestClient_PopulatesTraceIDFromParamOrAutoGenerates(t *testing.T) {
	rep := newRecordingReporter()
	c := migration.NewClientWithDeps(
		&stubConfigClient{status: migration.StatusValidationAll},
		rep,
		migration.NewDefaultGrayMatcher(),
		2*time.Second,
	)

	// 1. Explicit trace_id from paramHandler is propagated
	fnWithTrace := c.Wrap(
		"k",
		func(args ...any) map[string]any { return map[string]any{"trace_id": "tr-explicit-001"} },
		nil,
		func(args ...any) (any, error) { return "old", nil },
		func(args ...any) (any, error) { return "new", nil },
		nil,
	)
	if _, err := fnWithTrace(); err != nil {
		t.Fatalf("call failed: %v", err)
	}
	rep.waitCount(t, 1)
	if rep.reqs[0].TraceID != "tr-explicit-001" {
		t.Fatalf("expected explicit trace_id 'tr-explicit-001', got %q", rep.reqs[0].TraceID)
	}

	// 2. Missing trace_id auto-generates a non-empty trace_id
	fnAutoTrace := c.Wrap(
		"k",
		nil,
		nil,
		func(args ...any) (any, error) { return "old", nil },
		func(args ...any) (any, error) { return "new", nil },
		nil,
	)
	if _, err := fnAutoTrace(); err != nil {
		t.Fatalf("call failed: %v", err)
	}
	rep.waitCount(t, 2)
	if rep.reqs[1].TraceID == "" {
		t.Fatalf("expected auto-generated non-empty trace_id")
	}
}
