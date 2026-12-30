package diff

import (
	"github.com/HBulgat/migration-server/middleware"
	"github.com/gin-gonic/gin"
)

// RouterDeps 封装 Diff 上报网关路由所需的服务与 SDK 凭证校验依赖。
type RouterDeps struct {
	DiffService      *Service
	InternalToken    string
	SDKTokenVerifier middleware.SDKTokenVerifier
}

// RegisterRoutes 向 Gin 引擎注册单条与批量 Diff 上报路由。
func RegisterRoutes(r *gin.Engine, deps RouterDeps) {
	if deps.DiffService == nil {
		return
	}
	diffH := NewDiffHandler(deps.DiffService)
	diffGroup := r.Group("/api/v1/diff", middleware.SDKTokenAuth(deps.InternalToken, deps.SDKTokenVerifier))
	diffGroup.POST("", diffH.Execute)
	diffGroup.POST("/batch", diffH.ExecuteBatch)
}
