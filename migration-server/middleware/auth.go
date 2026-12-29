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

// TokenBlacklist tracks revoked JWT tokens until their natural expiration.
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

// SecurityHeaders adds standard defensive HTTP response headers.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "no-referrer")
		c.Next()
	}
}

// InternalToken validates X-Internal-Token and returns HTTP 200 + Result JSON on failure for SDK compatibility.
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

// BearerToken validates Authorization: Bearer <expected> and returns HTTP 401 on failure (used by /metrics for Grafana Cloud).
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

// JWT validates Authorization: Bearer <token> (HS256) and returns HTTP 200 + Result JSON on failure.
func JWT(secret string) gin.HandlerFunc {
	return JWTWithBlacklist(secret, nil)
}

// JWTWithBlacklist validates Bearer JWT and rejects tokens revoked via logout.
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
