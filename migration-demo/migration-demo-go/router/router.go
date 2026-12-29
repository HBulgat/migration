package router

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"

	"github.com/HBulgat/migration-demo-go/handler"
	"github.com/gin-gonic/gin"
)

func traceMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		traceID := strings.TrimSpace(c.GetHeader("X-Trace-Id"))
		if traceID == "" {
			var b [8]byte
			_, _ = rand.Read(b[:])
			traceID = "go-" + hex.EncodeToString(b[:])
		}
		c.Set("trace_id", traceID)
		c.Header("X-Trace-Id", traceID)
		c.Next()
	}
}

func New(h *handler.DemoHandler) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), traceMiddleware())

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "migration-demo-go"})
	})

	v1 := r.Group("/api/v1")
	v1.GET("/order/detail", h.GetOrderDetail)
	v1.GET("/user/profile", h.GetUserProfile)
	return r
}
