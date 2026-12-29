package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/HBulgat/migration-server/middleware"
	"github.com/gin-gonic/gin"
)

func TestBearerToken_Enforces401AndAllowsValidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/metrics", middleware.BearerToken("secret-tok"), func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	// 1. Missing Authorization -> 401
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if w1.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", w1.Code)
	}

	// 2. Wrong Bearer token -> 401
	req2 := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	req2.Header.Set("Authorization", "Bearer wrong")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 with wrong token, got %d", w2.Code)
	}

	// 3. Valid Bearer token -> 200
	req3 := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	req3.Header.Set("Authorization", "Bearer secret-tok")
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid token, got %d", w3.Code)
	}
}
