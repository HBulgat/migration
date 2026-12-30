package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/HBulgat/migration-server/config"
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
