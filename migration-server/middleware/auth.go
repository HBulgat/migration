package middleware

import (
	"crypto/subtle"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/HBulgat/migration-server/model"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const (
	ContextUserKey  = "auth_username"
	ContextTokenKey = "auth_raw_token"
	ContextExpKey   = "auth_token_exp"
)

// TokenBlacklist 记录已登出撤销的 JWT，并在令牌自然过期后自动清理。
type TokenBlacklist struct {
	mu      sync.RWMutex
	entries map[string]time.Time
}

func NewTokenBlacklist() *TokenBlacklist {
	return &TokenBlacklist{entries: make(map[string]time.Time)}
}

func (b *TokenBlacklist) Revoke(token string, exp time.Time) {
	if b == nil || token == "" {
		return
	}
	now := time.Now()
	if exp.IsZero() {
		exp = now.Add(24 * time.Hour)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for k, t := range b.entries {
		if now.After(t) {
			delete(b.entries, k)
		}
	}
	b.entries[token] = exp
}

func (b *TokenBlacklist) IsRevoked(token string) bool {
	if b == nil || token == "" {
		return false
	}
	b.mu.RLock()
	exp, ok := b.entries[token]
	b.mu.RUnlock()
	if !ok {
		return false
	}
	return time.Now().Before(exp)
}

// SecurityHeaders 为响应统一添加基础安全防御头。
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "no-referrer")
		c.Next()
	}
}

// InternalToken 校验 X-Internal-Token，失败时返回 HTTP 200 + 业务 401 以兼容 SDK。
func InternalToken(expected string) gin.HandlerFunc {
	return func(c *gin.Context) {
		got := c.GetHeader("X-Internal-Token")
		if expected == "" || subtle.ConstantTimeCompare([]byte(got), []byte(expected)) != 1 {
			c.AbortWithStatusJSON(http.StatusOK, model.Fail(model.CodeUnauthorized, "invalid internal token"))
			return
		}
		c.Next()
	}
}

// BearerToken 校验 Authorization: Bearer <expected>，失败返回 HTTP 401（用于 /metrics 等标准端点）。
func BearerToken(expected string) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			c.Header("WWW-Authenticate", `Bearer realm="migration-metrics"`)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
			return
		}
		got := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
		if expected == "" || subtle.ConstantTimeCompare([]byte(got), []byte(expected)) != 1 {
			c.Header("WWW-Authenticate", `Bearer realm="migration-metrics"`)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid bearer token"})
			return
		}
		c.Next()
	}
}

// JWT 校验 Authorization: Bearer <token>（HS256），失败返回 HTTP 200 + 业务 401。
func JWT(secret string) gin.HandlerFunc {
	return JWTWithBlacklist(secret, nil)
}

// JWTWithBlacklist 校验 Bearer JWT，并拦截已通过登出接口撤销的令牌。
func JWTWithBlacklist(secret string, blacklist *TokenBlacklist) gin.HandlerFunc {
	key := []byte(secret)
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusOK, model.Fail(model.CodeUnauthorized, "missing bearer token"))
			return
		}
		raw := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
		if blacklist != nil && blacklist.IsRevoked(raw) {
			c.AbortWithStatusJSON(http.StatusOK, model.Fail(model.CodeUnauthorized, "token has been revoked"))
			return
		}
		tok, err := jwt.Parse(raw, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return key, nil
		})
		if err != nil || !tok.Valid {
			c.AbortWithStatusJSON(http.StatusOK, model.Fail(model.CodeUnauthorized, "invalid or expired token"))
			return
		}
		c.Set(ContextTokenKey, raw)
		if claims, ok := tok.Claims.(jwt.MapClaims); ok {
			if sub, _ := claims["sub"].(string); sub != "" {
				c.Set(ContextUserKey, sub)
			}
			if expFloat, ok := claims["exp"].(float64); ok {
				c.Set(ContextExpKey, time.Unix(int64(expFloat), 0))
			}
		}
		c.Next()
	}
}
