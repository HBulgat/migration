package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/HBulgat/migration-server/middleware"
	"github.com/gin-gonic/gin"
)

func TestRateLimitByIP_Enforces429AndIsolatesClients(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/openapi.json", middleware.RateLimitByIP(2, time.Minute), func(c *gin.Context) {
		c.String(http.StatusOK, `{"ok":true}`)
	})

	doReq := func(ip string) int {
		req := httptest.NewRequest(http.MethodGet, "/openapi.json", nil)
		req.RemoteAddr = ip + ":12345"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}

	// IP A 前 2 次放行，第 3 次触发 429
	if code := doReq("10.0.0.1"); code != http.StatusOK {
		t.Fatalf("req 1 expected 200, got %d", code)
	}
	if code := doReq("10.0.0.1"); code != http.StatusOK {
		t.Fatalf("req 2 expected 200, got %d", code)
	}
	if code := doReq("10.0.0.1"); code != http.StatusTooManyRequests {
		t.Fatalf("req 3 expected 429, got %d", code)
	}

	// IP B 独立计数，首次应放行
	if code := doReq("10.0.0.2"); code != http.StatusOK {
		t.Fatalf("other IP expected 200, got %d", code)
	}
}
