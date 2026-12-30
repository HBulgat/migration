package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/HBulgat/migration-server/auth"
	"github.com/HBulgat/migration-server/model"
	"github.com/gin-gonic/gin"
)

const (
	ContextUserKey  = "auth_username"
	ContextTokenKey = "auth_raw_token"
	ContextExpKey   = "auth_token_exp"
)

// TokenBlacklist 复用 auth 包的撤销黑名单定义，保持包级向后兼容。
type TokenBlacklist = auth.TokenBlacklist

// NewTokenBlacklist 创建进程内 JWT 撤销黑名单。
func NewTokenBlacklist() *TokenBlacklist {
	return auth.NewTokenBlacklist()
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

// SDKTokenVerifier 定义动态 SDK 凭证校验器边界。
type SDKTokenVerifier interface {
	Verify(ctx context.Context, rawToken string) bool
}

// InternalToken 校验 X-Internal-Token，失败时返回 HTTP 200 + 业务 401 以兼容 SDK。
func InternalToken(expected string) gin.HandlerFunc {
	return SDKTokenAuth(expected, nil)
}

// SDKTokenAuth 优先校验平台签发的动态 SDK 凭证，并兼容静态 X-Internal-Token 配置。
func SDKTokenAuth(staticFallback string, verifier SDKTokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		got := c.GetHeader("X-Internal-Token")
		if got != "" {
			if verifier != nil && verifier.Verify(c.Request.Context(), got) {
				c.Next()
				return
			}
			if auth.VerifyInternalToken(got, staticFallback) {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusOK, model.Fail(model.CodeUnauthorized, "invalid internal token"))
	}
}

// BearerToken 校验 Authorization: Bearer <expected>，失败返回 HTTP 401（用于 /metrics 等标准端点）。
func BearerToken(expected string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.Header("WWW-Authenticate", `Bearer realm="migration-metrics"`)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
			return
		}
		got := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		if !auth.VerifyInternalToken(got, expected) {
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
	jwtSvc := auth.NewJWTService(secret, 0, blacklist)
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusOK, model.Fail(model.CodeUnauthorized, "missing bearer token"))
			return
		}
		raw := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		claims, err := jwtSvc.Verify(raw)
		if err != nil {
			msg := "invalid or expired token"
			if errors.Is(err, auth.ErrTokenRevoked) {
				msg = "token has been revoked"
			}
			c.AbortWithStatusJSON(http.StatusOK, model.Fail(model.CodeUnauthorized, msg))
			return
		}
		c.Set(ContextTokenKey, raw)
		if claims.Username != "" {
			c.Set(ContextUserKey, claims.Username)
		}
		if !claims.ExpiresAt.IsZero() {
			c.Set(ContextExpKey, claims.ExpiresAt)
		}
		c.Next()
	}
}
