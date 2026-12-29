package mcp

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"

	mcphandler "github.com/HBulgat/migration-server/mcp/handler"
	"github.com/HBulgat/migration-server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// Deps 复用 mcp/handler 包的依赖定义。
type Deps = mcphandler.Deps

// RegisterRoutes 注册 Streamable HTTP MCP 路由（POST /mcp）及鉴权中间件。
func RegisterRoutes(r *gin.Engine, deps Deps) {
	if deps.Version == "" {
		deps.Version = "2.0.0"
	}
	h := mcphandler.NewMCPHandler(deps)
	authMw := mcpAuthMiddleware(deps.JWTSecret, deps.InternalToken, deps.TokenBlacklist)

	r.POST("/mcp", authMw, h.HandlePost)
	r.GET("/mcp", authMw, func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, gin.H{"error": "use POST /mcp for MCP JSON-RPC requests"})
	})
}

// mcpAuthMiddleware 校验 MCP 请求的 X-Internal-Token 或未撤销的 Bearer JWT。
func mcpAuthMiddleware(jwtSecret, internalToken string, blacklist *middleware.TokenBlacklist) gin.HandlerFunc {
	key := []byte(jwtSecret)
	return func(c *gin.Context) {
		// 优先校验静态服务令牌 X-Internal-Token
		if tok := c.GetHeader("X-Internal-Token"); tok != "" && internalToken != "" {
			if subtle.ConstantTimeCompare([]byte(tok), []byte(internalToken)) == 1 {
				c.Next()
				return
			}
		}

		// 其次校验管理员 Bearer JWT（同时检查登出撤销黑名单）
		auth := c.GetHeader("Authorization")
		if strings.HasPrefix(auth, "Bearer ") {
			raw := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
			if blacklist == nil || !blacklist.IsRevoked(raw) {
				parsed, err := jwt.Parse(raw, func(t *jwt.Token) (any, error) {
					if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
						return nil, jwt.ErrSignatureInvalid
					}
					return key, nil
				})
				if err == nil && parsed.Valid {
					c.Next()
					return
				}
			}
		}

		c.Header("WWW-Authenticate", `Bearer realm="migration-mcp"`)
		c.AbortWithStatusJSON(http.StatusUnauthorized, map[string]any{
			"jsonrpc": "2.0",
			"id":      json.RawMessage("null"),
			"error":   map[string]any{"code": -32001, "message": "unauthorized: provide Authorization: Bearer <jwt> or X-Internal-Token"},
		})
	}
}
