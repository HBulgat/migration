package mcp

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/HBulgat/migration-server/auth"
	"github.com/HBulgat/migration-server/middleware"
	"github.com/HBulgat/migration-server/service"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/HBulgat/migration-server/store/recordstore"
	"github.com/gin-gonic/gin"
)

// Deps 封装 MCP 路由层所需的存储、校验与管理员 JWT 鉴权依赖。
type Deps struct {
	ConfigStore    configstore.Store
	RecordStore    recordstore.Store
	CELValidator   service.CELValidator
	TokenBlacklist *middleware.TokenBlacklist
	JWTSecret      string
	ServiceName    string
	Version        string
}

// RegisterRoutes 注册 Streamable HTTP MCP 路由（POST /mcp）及管理员 JWT 鉴权中间件。
func RegisterRoutes(r *gin.Engine, deps Deps) {
	h := NewMCPHandler(HandlerDeps{
		TaskService:     service.NewTaskService(deps.ConfigStore),
		RuleService:     service.NewRuleService(deps.ConfigStore, deps.CELValidator),
		AlertService:    service.NewAlertService(deps.ConfigStore),
		RecordService:   service.NewRecordService(deps.RecordStore),
		SDKTokenService: service.NewSDKTokenService(deps.ConfigStore),
		ServiceName:     deps.ServiceName,
		Version:         deps.Version,
	})
	authMw := mcpAuthMiddleware(deps.JWTSecret, deps.TokenBlacklist)

	r.POST("/mcp", authMw, h.HandlePost)
	r.GET("/mcp", authMw, func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, gin.H{"error": "use POST /mcp for MCP JSON-RPC requests"})
	})
}

// mcpAuthMiddleware 仅校验未撤销的管理员 Bearer JWT，与 Admin API、CLI 共享同一套登录凭证。
func mcpAuthMiddleware(jwtSecret string, blacklist *middleware.TokenBlacklist) gin.HandlerFunc {
	jwtSvc := auth.NewJWTService(jwtSecret, 0, blacklist)
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			raw := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
			if _, err := jwtSvc.Verify(raw); err == nil {
				c.Next()
				return
			}
		}

		c.Header("WWW-Authenticate", `Bearer realm="migration-mcp"`)
		c.AbortWithStatusJSON(http.StatusUnauthorized, map[string]any{
			"jsonrpc": "2.0",
			"id":      json.RawMessage("null"),
			"error":   map[string]any{"code": -32001, "message": "unauthorized: provide Authorization: Bearer <jwt>"},
		})
	}
}
