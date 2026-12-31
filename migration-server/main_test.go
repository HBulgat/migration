package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/HBulgat/migration-server/config"
	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/HBulgat/migration-server/store/recordstore"
	"github.com/gin-gonic/gin"
)

func newTestConfig(mode string) *config.Config {
	cfg, _ := config.Load("")
	cfg.Server.Mode = mode
	cfg.Auth.JWTSecret = "0123456789abcdef0123456789abcdef"
	cfg.Auth.InternalToken = "internal-test-token"
	cfg.MySQL.RecordRetention = 0
	return cfg
}

func TestBuildApp_ModeIsolation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("admin mode mounts admin/mcp/sdk and does not mount diff", func(t *testing.T) {
		app, err := buildApp(newTestConfig("admin"), configstore.NewMemoryStore(), recordstore.NewMemoryStore())
		if err != nil {
			t.Fatalf("buildApp(admin) failed: %v", err)
		}
		defer app.Close()

		// /api/v1/diff 不应注册（404）
		dw := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/diff", bytes.NewBufferString(`{}`))
		app.Engine.ServeHTTP(dw, req)
		if dw.Code != http.StatusNotFound {
			t.Fatalf("expected 404 for /api/v1/diff in admin mode, got %d", dw.Code)
		}

		// /api/v1/auth/challenge 应可用（200）
		aw := httptest.NewRecorder()
		app.Engine.ServeHTTP(aw, httptest.NewRequest(http.MethodGet, "/api/v1/auth/challenge", nil))
		if aw.Code != http.StatusOK {
			t.Fatalf("expected 200 for /api/v1/auth/challenge in admin mode, got %d", aw.Code)
		}
	})

	t.Run("diff mode mounts diff and does not mount admin/mcp/sdk", func(t *testing.T) {
		app, err := buildApp(newTestConfig("diff"), configstore.NewMemoryStore(), recordstore.NewMemoryStore())
		if err != nil {
			t.Fatalf("buildApp(diff) failed: %v", err)
		}
		defer app.Close()

		// /api/v1/auth/challenge 不应注册（404）
		aw := httptest.NewRecorder()
		app.Engine.ServeHTTP(aw, httptest.NewRequest(http.MethodGet, "/api/v1/auth/challenge", nil))
		if aw.Code != http.StatusNotFound {
			t.Fatalf("expected 404 for admin route in diff mode, got %d", aw.Code)
		}

		// /mcp 不应注册（404）
		mw := httptest.NewRecorder()
		app.Engine.ServeHTTP(mw, httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{}`)))
		if mw.Code != http.StatusNotFound {
			t.Fatalf("expected 404 for /mcp in diff mode, got %d", mw.Code)
		}

		// /api/v1/diff 应注册（200）
		dw := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/diff", bytes.NewBufferString(`{"migration_key":"k1","old_json":"{}","new_json":"{}"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Internal-Token", "internal-test-token")
		app.Engine.ServeHTTP(dw, req)
		if dw.Code != http.StatusOK {
			t.Fatalf("expected 200 for /api/v1/diff in diff mode, got %d", dw.Code)
		}
	})
}

func sha256HexMain(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func TestBuildApp_DynamicSDKTokenEndToEnd(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := newTestConfig("all")
	cfg.Auth.Username = "admin"
	cfg.Auth.Password = "secret123"

	cfgStore := configstore.NewMemoryStore()
	_ = cfgStore.CreateTask(context.Background(), &model.MigrationTask{
		MigrationKey: "order-query",
		Status:       model.StatusValidationAll,
	})
	app, err := buildApp(cfg, cfgStore, recordstore.NewMemoryStore())
	if err != nil {
		t.Fatalf("buildApp(all) failed: %v", err)
	}
	defer app.Close()

	// 1. 管理员 Challenge-Response 登录拿到 JWT
	cw := httptest.NewRecorder()
	app.Engine.ServeHTTP(cw, httptest.NewRequest(http.MethodGet, "/api/v1/auth/challenge", nil))
	var ch model.Result[struct {
		Nonce string `json:"nonce"`
	}]
	_ = json.Unmarshal(cw.Body.Bytes(), &ch)
	proof := sha256HexMain(sha256HexMain("admin:secret123") + ":" + ch.Data.Nonce)
	loginBody, _ := json.Marshal(map[string]string{"username": "admin", "nonce": ch.Data.Nonce, "password_hash": proof})
	lw := httptest.NewRecorder()
	lreq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginBody))
	lreq.Header.Set("Content-Type", "application/json")
	app.Engine.ServeHTTP(lw, lreq)
	var loginResp model.Result[struct {
		Token string `json:"token"`
	}]
	_ = json.Unmarshal(lw.Body.Bytes(), &loginResp)
	jwtHeader := "Bearer " + loginResp.Data.Token

	// 2. 管理员为线上服务生成动态 SDK 凭证
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/sdk_token/create", bytes.NewBufferString(`{"name":"order-service-prod","description":"prod"}`))
	createReq.Header.Set("Content-Type", "application/json")
	createReq.Header.Set("Authorization", jwtHeader)
	crw := httptest.NewRecorder()
	app.Engine.ServeHTTP(crw, createReq)
	var created model.Result[model.SDKTokenCreateResult]
	_ = json.Unmarshal(crw.Body.Bytes(), &created)
	if created.Code != model.CodeSuccess || created.Data.PlainToken == "" {
		t.Fatalf("create sdk token failed: %+v", created)
	}
	sdkToken := created.Data.PlainToken
	tokenID := created.Data.Token.TokenID

	// 3. 动态 SDK 凭证可正常调用 SDK 配置查询与 Diff 上报
	sdkReq := httptest.NewRequest(http.MethodPost, "/api/internal/sdk/migration_task/query", bytes.NewBufferString(`{"migration_key":"order-query"}`))
	sdkReq.Header.Set("Content-Type", "application/json")
	sdkReq.Header.Set("X-Internal-Token", sdkToken)
	sw := httptest.NewRecorder()
	app.Engine.ServeHTTP(sw, sdkReq)
	var taskResp model.Result[model.MigrationTask]
	_ = json.Unmarshal(sw.Body.Bytes(), &taskResp)
	if taskResp.Code != model.CodeSuccess || taskResp.Data.MigrationKey != "order-query" {
		t.Fatalf("expected SDK token to access /api/internal/sdk, got %+v", taskResp)
	}

	// 4. 动态 SDK 凭证必须被 MCP 拒绝（401）
	mcpReq := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	mcpReq.Header.Set("Content-Type", "application/json")
	mcpReq.Header.Set("X-Internal-Token", sdkToken)
	mw := httptest.NewRecorder()
	app.Engine.ServeHTTP(mw, mcpReq)
	if mw.Code != http.StatusUnauthorized {
		t.Fatalf("expected SDK token to be rejected on /mcp (401), got %d", mw.Code)
	}

	// 5. 管理员停用该 SDK 凭证后，SDK 请求立即被拒绝
	disBody, _ := json.Marshal(map[string]any{"token_id": tokenID, "enable": false})
	disReq := httptest.NewRequest(http.MethodPost, "/api/v1/sdk_token/update_enable", bytes.NewReader(disBody))
	disReq.Header.Set("Content-Type", "application/json")
	disReq.Header.Set("Authorization", jwtHeader)
	app.Engine.ServeHTTP(httptest.NewRecorder(), disReq)

	sdkReq2 := httptest.NewRequest(http.MethodPost, "/api/internal/sdk/migration_task/query", bytes.NewBufferString(`{"migration_key":"order-query"}`))
	sdkReq2.Header.Set("Content-Type", "application/json")
	sdkReq2.Header.Set("X-Internal-Token", sdkToken)
	sw2 := httptest.NewRecorder()
	app.Engine.ServeHTTP(sw2, sdkReq2)
	var denied model.Result[any]
	_ = json.Unmarshal(sw2.Body.Bytes(), &denied)
	if denied.Code != model.CodeUnauthorized {
		t.Fatalf("expected disabled SDK token to be denied, got %+v", denied)
	}
}

func TestBuildApp_OpenAPIEndpointsInMemoryAndRateLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cfg := newTestConfig("admin")
	cfg.Server.OpenAPIRateLimitPerMin = 2

	app, err := buildApp(cfg, configstore.NewMemoryStore(), recordstore.NewMemoryStore())
	if err != nil {
		t.Fatalf("buildApp failed: %v", err)
	}
	defer app.Close()

	// 1. 公开只读访问 /openapi.json（纯内存生成，零磁盘文件）
	w1 := httptest.NewRecorder()
	req1 := httptest.NewRequest(http.MethodGet, "/openapi.json", nil)
	req1.RemoteAddr = "192.168.1.10:5000"
	app.Engine.ServeHTTP(w1, req1)
	if w1.Code != http.StatusOK || !strings.Contains(w1.Body.String(), `"openapi": "3.0.3"`) {
		t.Fatalf("expected 200 OpenAPI 3.0.3 JSON, got %d %s", w1.Code, w1.Body.String())
	}

	// 2. 公开只读访问 /openapi.yaml
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/openapi.yaml", nil)
	req2.RemoteAddr = "192.168.1.10:5000"
	app.Engine.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK || !strings.Contains(w2.Body.String(), "openapi: 3.0.3") {
		t.Fatalf("expected 200 OpenAPI 3.0.3 YAML, got %d %s", w2.Code, w2.Body.String())
	}

	// 3. 第 3 次同 IP 请求超出限流阈值 (2/min) -> 返回 429
	w3 := httptest.NewRecorder()
	req3 := httptest.NewRequest(http.MethodGet, "/openapi.json", nil)
	req3.RemoteAddr = "192.168.1.10:5000"
	app.Engine.ServeHTTP(w3, req3)
	if w3.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after exceeding rate limit, got %d", w3.Code)
	}
}
