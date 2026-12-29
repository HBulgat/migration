package api

import (
	apihandler "github.com/HBulgat/migration-server/api/handler"
	"github.com/HBulgat/migration-server/diff"
	diffhandler "github.com/HBulgat/migration-server/diff/handler"
	"github.com/HBulgat/migration-server/middleware"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/gin-gonic/gin"
)

// Deps 封装面向 SDK 高速网关层的依赖（当前为 HTTP，可扩展为 RPC/gRPC）。
type Deps struct {
	ConfigStore   configstore.Store
	DiffService   *diff.Service
	InternalToken string
}

// RegisterRoutes 注册面向 SDK 的配置查询路由与 Diff 异步上报路由。
func RegisterRoutes(r *gin.Engine, deps Deps) {
	auth := middleware.InternalToken(deps.InternalToken)

	if deps.ConfigStore != nil {
		sdkH := apihandler.NewSDKHandler(deps.ConfigStore)
		sdk := r.Group("/api/internal/sdk", auth)
		sdk.POST("/migration_task/query", sdkH.QueryTask)
		sdk.GET("/gray_rule/list", sdkH.ListGrayRules)
	}

	if deps.DiffService != nil {
		diffH := diffhandler.NewDiffHandler(deps.DiffService)
		diffGroup := r.Group("/api/v1/diff", auth)
		diffGroup.POST("", diffH.Execute)
		diffGroup.POST("/batch", diffH.ExecuteBatch)
	}
}
