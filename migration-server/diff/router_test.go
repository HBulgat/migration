package diff_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/HBulgat/migration-server/diff"
	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/HBulgat/migration-server/store/recordstore"
	"github.com/gin-gonic/gin"
)

func TestDiffRouter_ExecuteAndAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfgStore := configstore.NewMemoryStore()
	recStore := recordstore.NewMemoryStore()
	eng, err := diff.NewEngine()
	if err != nil {
		t.Fatalf("NewEngine failed: %v", err)
	}
	diffSvc := diff.NewService(eng, cfgStore, recStore, nil)

	r := gin.New()
	diff.RegisterRoutes(r, diff.RouterDeps{
		DiffService:   diffSvc,
		InternalToken: "diff-secret",
	})

	// 缺少内部令牌返回 HTTP 200 + 401 业务码
	unauthReq := httptest.NewRequest(http.MethodPost, "/api/v1/diff", bytes.NewBufferString(`{"migration_key":"k1","old_json":"{}","new_json":"{}"}`))
	unauthReq.Header.Set("Content-Type", "application/json")
	uw := httptest.NewRecorder()
	r.ServeHTTP(uw, unauthReq)
	var unauthResp model.Result[any]
	_ = json.Unmarshal(uw.Body.Bytes(), &unauthResp)
	if uw.Code != http.StatusOK || unauthResp.Code != model.CodeUnauthorized {
		t.Fatalf("expected unauthorized response, status=%d resp=%+v", uw.Code, unauthResp)
	}

	// 携带合法内部令牌可执行 Diff 并落库
	body := `{"migration_key":"order-query","trace_id":"tr-1","old_json":"{\"price\":10}","new_json":"{\"price\":20}"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/diff", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Token", "diff-secret")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var resp model.Result[diff.Result]
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response failed: %v", err)
	}
	if resp.Code != model.CodeSuccess || !resp.Data.HasDiff {
		t.Fatalf("expected diff result, got %+v", resp)
	}
	page, err := recStore.List(context.Background(), recordstore.ListFilter{MigrationKey: "order-query", Page: 1, PageSize: 10})
	if err != nil || page.Total != 1 {
		t.Fatalf("expected 1 persisted record, total=%d err=%v", page.Total, err)
	}
}
