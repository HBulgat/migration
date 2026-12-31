package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimitByIP 基于客户端 IP 的滑动窗口限流中间件，超限时返回 HTTP 429 与 Retry-After 头。
func RateLimitByIP(maxReq int, window time.Duration) gin.HandlerFunc {
	if maxReq <= 0 {
		maxReq = 30
	}
	if window <= 0 {
		window = time.Minute
	}

	var (
		mu      sync.Mutex
		buckets = make(map[string][]time.Time)
	)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()
		cutoff := now.Add(-window)

		mu.Lock()
		// 防止极端高基数 IP 导致内存增长
		if len(buckets) > 10000 {
			for k, hist := range buckets {
				if len(hist) == 0 || !hist[len(hist)-1].After(cutoff) {
					delete(buckets, k)
				}
			}
		}

		hist := buckets[ip]
		kept := hist[:0]
		for _, ts := range hist {
			if ts.After(cutoff) {
				kept = append(kept, ts)
			}
		}
		if len(kept) >= maxReq {
			buckets[ip] = kept
			retrySec := int(window.Seconds())
			if retrySec < 1 {
				retrySec = 1
			}
			mu.Unlock()
			c.Header("Retry-After", strconv.Itoa(retrySec))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"code":    http.StatusTooManyRequests,
				"message": "rate limit exceeded, please retry later",
			})
			return
		}
		buckets[ip] = append(kept, now)
		mu.Unlock()

		c.Next()
	}
}
