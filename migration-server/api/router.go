package api

import (
	"github.com/HBulgat/migration-server/middleware"
	"github.com/gin-gonic/gin"
)

// Deps 封装面向 SDK 高速只读网关层的依赖（仅依赖配置读接口，与 Diff 引擎完全解耦）。
type Deps struct {
	ConfigStore      SDKConfigReader
	InternalToken    string
	SDKTokenVerifier middleware.SDKTokenVerifier
}

// RegisterRoutes 注册面向 SDK 的迁移任务与灰度规则只读查询路由。
func RegisterRoutes(r *gin.Engine, deps Deps) {
	if deps.ConfigStore == nil {
		return
	}
	auth := middleware.SDKTokenAuth(deps.InternalToken, deps.SDKTokenVerifier)
	sdkH := NewSDKHandler(deps.ConfigStore)
	sdk := r.Group("/api/internal/sdk", auth)
	sdk.POST("/migration_task/query", sdkH.QueryTask)
	sdk.GET("/gray_rule/list", sdkH.ListGrayRules)
}
