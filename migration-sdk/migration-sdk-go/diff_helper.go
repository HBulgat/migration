package migration

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

// WrapTyped 提供类型安全的泛型包装器，简化业务方对 Client.Wrap 的调用。
func WrapTyped[Req any, Resp any](
	c *Client,
	migrationKey string,
	paramHandler func(Req) map[string]any,
	postProcessor PostProcessor,
	oldFunc func(Req) (Resp, error),
	newFunc func(Req) (Resp, error),
	fallbackFunc func(Req) (Resp, error),
) func(Req) (Resp, error) {
	adapt := func(fn func(Req) (Resp, error)) Function {
		if fn == nil {
			return nil
		}
		return func(args ...any) (any, error) {
			return fn(args[0].(Req))
		}
	}
	var ph ParamHandler
	if paramHandler != nil {
		ph = func(args ...any) map[string]any {
			return paramHandler(args[0].(Req))
		}
	}
	wrapped := c.Wrap(migrationKey, ph, postProcessor, adapt(oldFunc), adapt(newFunc), adapt(fallbackFunc))
	return func(req Req) (Resp, error) {
		var zero Resp
		res, err := wrapped(req)
		if err != nil {
			return zero, err
		}
		if res == nil {
			return zero, nil
		}
		return res.(Resp), nil
	}
}

// sendDiff 构造 DiffRequest 并投递至异步上报器。
func (c *Client) sendDiff(
	migrationKey string,
	status TaskStatus,
	grayRules []GrayRule,
	grayParam map[string]any,
	grayHit bool,
	fallbackTriggered bool,
	postProcessor PostProcessor,
	oldRes invocationResult,
	newRes invocationResult,
) {
	if c.diffReporter == nil {
		return
	}
	var rawOld, rawNew any
	if oldRes.err == nil {
		rawOld = oldRes.val
	}
	if newRes.err == nil {
		rawNew = newRes.val
	}
	if postProcessor != nil {
		rawOld, rawNew = postProcessor.Process(migrationKey, rawOld, rawNew)
	}

	req := &DiffRequest{
		MigrationKey:      migrationKey,
		TraceID:           resolveTraceID(grayParam),
		OldCostTimeMs:     int(oldRes.costMs),
		NewCostTimeMs:     int(newRes.costMs),
		OldSuccess:        oldRes.err == nil,
		NewSuccess:        newRes.err == nil,
		MigrationStatus:   int(status),
		GrayHit:           grayHit,
		FallbackTriggered: fallbackTriggered,
	}
	if oldRes.err == nil {
		if b, err := json.Marshal(rawOld); err == nil {
			req.OldJSON = string(b)
		}
	} else {
		req.OldErrorMessage = oldRes.err.Error()
	}
	if newRes.err == nil {
		if b, err := json.Marshal(rawNew); err == nil {
			req.NewJSON = string(b)
		}
	} else {
		req.NewErrorMessage = newRes.err.Error()
	}
	if b, err := json.Marshal(grayParam); err == nil {
		req.GrayParam = string(b)
	}
	if len(grayRules) > 0 {
		if b, err := json.Marshal(grayRules); err == nil {
			req.GrayRules = string(b)
		}
	}

	c.diffReporter.ReportAsync(req)
}

// resolveTraceID 优先从灰度参数提取 trace_id / traceId，缺失时自动生成随机链路 ID。
func resolveTraceID(grayParam map[string]any) string {
	for _, k := range []string{"trace_id", "traceId"} {
		if v, ok := grayParam[k]; ok && v != nil {
			if s := strings.TrimSpace(fmt.Sprint(v)); s != "" {
				return s
			}
		}
	}
	var b [8]byte
	_, _ = rand.Read(b[:])
	return "tr-" + hex.EncodeToString(b[:])
}
