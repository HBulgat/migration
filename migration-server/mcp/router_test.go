package mcp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/HBulgat/migration-server/diff"
	"github.com/HBulgat/migration-server/mcp"
	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/HBulgat/migration-server/store/recordstore"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const (
	testJWTSecret     = "test-mcp-jwt-secret-key-at-least-32-bytes"
	testInternalToken = "TEST_MCP_INTERNAL_TOKEN"
)

func setupMCPTestRouter(t *testing.T) (*gin.Engine, configstore.Store, recordstore.Store) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	cfgStore := configstore.NewMemoryStore()
	recStore := recordstore.NewMemoryStore()
	engine, err := diff.NewEngine()
	if err != nil {
		t.Fatalf("new diff engine: %v", err)
	}

	r := gin.New()
	mcp.RegisterRoutes(r, mcp.Deps{
		ConfigStore:   cfgStore,
		RecordStore:   recStore,
		CELValidator:  engine,
		JWTSecret:     testJWTSecret,
		InternalToken: testInternalToken,
		Version:       "2.0.0",
	})
	return r, cfgStore, recStore
}

func issueTestJWT(t *testing.T) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "admin",
		"exp": time.Now().Add(time.Hour).Unix(),
	})
	s, err := tok.SignedString([]byte(testJWTSecret))
	if err != nil {
		t.Fatalf("sign jwt: %v", err)
	}
	return s
}

func postMCP(t *testing.T, r http.Handler, authHeader, internalToken string, payload any) *httptest.ResponseRecorder {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	if internalToken != "" {
		req.Header.Set("X-Internal-Token", internalToken)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestMCP_AuthRequired(t *testing.T) {
	r, _, _ := setupMCPTestRouter(t)

	// Missing auth -> 401
	w := postMCP(t, r, "", "", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"})
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without auth, got %d: %s", w.Code, w.Body.String())
	}

	// Valid Bearer JWT -> 200
	w2 := postMCP(t, r, "Bearer "+issueTestJWT(t), "", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"})
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid JWT, got %d: %s", w2.Code, w2.Body.String())
	}

	// Valid X-Internal-Token -> 200
	w3 := postMCP(t, r, "", testInternalToken, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"})
	if w3.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid internal token, got %d: %s", w3.Code, w3.Body.String())
	}
}

func TestMCP_InitializeToolsAndEndToEndCRUD(t *testing.T) {
	r, cfgStore, recStore := setupMCPTestRouter(t)
	_ = cfgStore.CreateTask(context.Background(), &model.MigrationTask{
		MigrationKey: "order-detail",
		Status:       model.StatusValidationGray,
		Description:  "initial",
	})
	_ = recStore.Save(context.Background(), &model.DiffRecord{
		MigrationKey:  "order-detail",
		TraceID:       "tr-1",
		OldResponse:   `{"a":1}`,
		NewResponse:   `{"a":2}`,
		HasDiff:       true,
		OldCostTimeMs: 10,
		NewCostTimeMs: 5,
		CreateTime:    time.Now(),
	})

	jwtHeader := "Bearer " + issueTestJWT(t)

	// 1. initialize
	wInit := postMCP(t, r, jwtHeader, "", map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "initialize",
		"params": map[string]any{"protocolVersion": "2025-03-26"},
	})
	if wInit.Code != http.StatusOK || !strings.Contains(wInit.Body.String(), `"bulgat.migration.admin"`) {
		t.Fatalf("unexpected initialize response (%d): %s", wInit.Code, wInit.Body.String())
	}

	// 2. notification -> 202 Accepted
	wNotif := postMCP(t, r, jwtHeader, "", map[string]any{
		"jsonrpc": "2.0", "method": "notifications/initialized",
	})
	if wNotif.Code != http.StatusAccepted {
		t.Fatalf("expected 202 for notification, got %d", wNotif.Code)
	}

	// 3. tools/list
	wList := postMCP(t, r, jwtHeader, "", map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"})
	if wList.Code != http.StatusOK || !strings.Contains(wList.Body.String(), "migration_task_update_status") || !strings.Contains(wList.Body.String(), "migration_diff_statistics") {
		t.Fatalf("unexpected tools/list: %s", wList.Body.String())
	}

	// 4. tools/call: update task status
	wUpdate := postMCP(t, r, jwtHeader, "", map[string]any{
		"jsonrpc": "2.0", "id": 3, "method": "tools/call",
		"params": map[string]any{
			"name": "migration_task_update_status",
			"arguments": map[string]any{
				"migration_key": "order-detail",
				"status":        3,
			},
		},
	})
	if wUpdate.Code != http.StatusOK || !strings.Contains(wUpdate.Body.String(), `\"status\": 3`) {
		t.Fatalf("unexpected update_status response: %s", wUpdate.Body.String())
	}

	// 5. tools/call: create invalid CEL diff rule -> isError: true
	wBadCEL := postMCP(t, r, jwtHeader, "", map[string]any{
		"jsonrpc": "2.0", "id": 4, "method": "tools/call",
		"params": map[string]any{
			"name": "migration_diff_rule_create",
			"arguments": map[string]any{
				"migration_key": "order-detail",
				"rule_type":     "SCRIPT",
				"field_path":    "$.a",
				"rule_value":    "invalid === cel ???",
			},
		},
	})
	if !strings.Contains(wBadCEL.Body.String(), `"isError":true`) {
		t.Fatalf("expected isError=true for invalid CEL, got: %s", wBadCEL.Body.String())
	}

	// 6. resources/read: migration://statistics
	wStats := postMCP(t, r, jwtHeader, "", map[string]any{
		"jsonrpc": "2.0", "id": 5, "method": "resources/read",
		"params": map[string]any{"uri": "migration://statistics"},
	})
	if wStats.Code != http.StatusOK || !strings.Contains(wStats.Body.String(), `\"diff_count\": 1`) {
		t.Fatalf("unexpected resources/read response: %s", wStats.Body.String())
	}
}

func TestMCP_CustomServiceName(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	mcp.RegisterRoutes(r, mcp.Deps{
		ConfigStore:   configstore.NewMemoryStore(),
		RecordStore:   recordstore.NewMemoryStore(),
		JWTSecret:     testJWTSecret,
		InternalToken: testInternalToken,
		ServiceName:   "custom.migration.admin",
		Version:       "2.0.0",
	})
	w := postMCP(t, r, "", testInternalToken, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize"})
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"name":"custom.migration.admin"`) {
		t.Fatalf("expected custom service name in initialize response, got: %s", w.Body.String())
	}
}
