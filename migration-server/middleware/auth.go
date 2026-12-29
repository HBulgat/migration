package middleware

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/HBulgat/migration-server/model"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const ContextUserKey = "auth_username"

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
	key := []byte(secret)
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusOK, model.Fail(model.CodeUnauthorized, "missing bearer token"))
			return
		}
		raw := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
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
		if claims, ok := tok.Claims.(jwt.MapClaims); ok {
			if sub, _ := claims["sub"].(string); sub != "" {
				c.Set(ContextUserKey, sub)
			}
		}
		c.Next()
	}
}
