package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/HBulgat/migration-server/api"
	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/gin-gonic/gin"
)

func setupAPIRouter(t *testing.T) (*gin.Engine, configstore.Store) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	cfgStore := configstore.NewCachedStore(configstore.NewMemoryStore(), 10*time.Second)

	r := gin.New()
	api.RegisterRoutes(r, api.Deps{
		ConfigStore:   cfgStore,
		InternalToken: "secret-sdk-token",
	})
	return r, cfgStore
}

func TestSDKAPI_AuthAndConfigEndpoints(t *testing.T) {
	r, cfgStore := setupAPIRouter(t)
	ctx := context.Background()

	_ = cfgStore.CreateTask(ctx, &model.MigrationTask{
		MigrationKey: "order-query",
		Status:       model.StatusValidationGray,
		Description:  "order query",
	})
	_ = cfgStore.CreateGrayRule(ctx, &model.GrayRule{
		RuleID:       "gr-1",
		MigrationKey: "order-query",
		RuleType:     model.GrayRulePercentage,
		RuleValue:    "30",
		Enable:       true,
	})

	t.Run("missing internal token returns HTTP 200 with unauthorized business code", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/internal/sdk/migration_task/query", bytes.NewBufferString(`{"migration_key":"order-query"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected HTTP 200 for compatibility, got %d", w.Code)
		}
		var resp model.Result[any]
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal response failed: %v", err)
		}
		if resp.Code != model.CodeUnauthorized {
			t.Fatalf("expected code %d, got %d", model.CodeUnauthorized, resp.Code)
		}
	})

	t.Run("query migration task and list gray rules with valid token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/internal/sdk/migration_task/query", bytes.NewBufferString(`{"migration_key":"order-query"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Internal-Token", "secret-sdk-token")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		var taskResp model.Result[model.MigrationTask]
		if err := json.Unmarshal(w.Body.Bytes(), &taskResp); err != nil {
			t.Fatalf("unmarshal task response failed: %v", err)
		}
		if taskResp.Code != model.CodeSuccess || taskResp.Data.Status != model.StatusValidationGray {
			t.Fatalf("unexpected task response: %+v", taskResp)
		}

		req2 := httptest.NewRequest(http.MethodGet, "/api/internal/sdk/gray_rule/list?migration_key=order-query", nil)
		req2.Header.Set("X-Internal-Token", "secret-sdk-token")
		w2 := httptest.NewRecorder()
		r.ServeHTTP(w2, req2)

		var grayResp model.Result[[]model.GrayRule]
		if err := json.Unmarshal(w2.Body.Bytes(), &grayResp); err != nil {
			t.Fatalf("unmarshal gray response failed: %v", err)
		}
		if grayResp.Code != model.CodeSuccess || len(grayResp.Data) != 1 || grayResp.Data[0].RuleValue != "30" {
			t.Fatalf("unexpected gray response: %+v", grayResp)
		}
	})
}
