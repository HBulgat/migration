package admin

import (
	adminhandler "github.com/HBulgat/migration-server/admin/handler"
	"github.com/HBulgat/migration-server/diff"
	"github.com/HBulgat/migration-server/middleware"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/HBulgat/migration-server/store/recordstore"
	"github.com/gin-gonic/gin"
)

// AuthConfig 复用 handler 包的认证配置类型定义。
type AuthConfig = adminhandler.AuthConfig

// Deps 封装管理端模块所需的底层存储、Diff 引擎与认证依赖。
type Deps struct {
	ConfigStore    configstore.Store
	RecordStore    recordstore.Store
	DiffEngine     *diff.Engine
	TokenBlacklist *middleware.TokenBlacklist
	Auth           AuthConfig
}

// RegisterRoutes 向 Gin 引擎注册全部管理端路由。
func RegisterRoutes(r *gin.Engine, deps Deps) {
	blacklist := deps.TokenBlacklist
	if blacklist == nil {
		blacklist = middleware.NewTokenBlacklist()
	}

	authH := adminhandler.NewAuthHandler(deps.Auth, blacklist)
	taskH := adminhandler.NewTaskHandler(deps.ConfigStore)
	ruleH := adminhandler.NewRuleHandler(deps.ConfigStore, deps.DiffEngine)
	recordH := adminhandler.NewRecordHandler(deps.RecordStore)
	alertH := adminhandler.NewAlertHandler(deps.ConfigStore)

	// 公开认证接口（挑战码与非明文登录）
	r.GET("/api/v1/auth/challenge", authH.Challenge)
	r.POST("/api/v1/auth/login", authH.Login)

	// 需要 Bearer JWT 鉴权的管理端接口
	protected := r.Group("/api/v1", middleware.JWTWithBlacklist(deps.Auth.JWTSecret, blacklist))

	// 认证会话
	protected.POST("/auth/logout", authH.Logout)
	protected.GET("/auth/query_current_user", authH.CurrentUser)

	// 迁移任务管理
	t := protected.Group("/migration_task")
	t.POST("/create", taskH.Create)
	t.POST("/update", taskH.Update)
	t.POST("/update_status", taskH.UpdateStatus)
	t.POST("/query", taskH.Query)
	t.POST("/delete", taskH.Delete)
	t.GET("/list_all", taskH.ListAll)
	t.GET("/list", taskH.List)

	// 灰度规则管理
	gr := protected.Group("/gray_rule")
	gr.POST("/create", ruleH.CreateGrayRule)
	gr.POST("/update", ruleH.UpdateGrayRule)
	gr.POST("/update_enable", ruleH.UpdateGrayRuleEnable)
	gr.POST("/delete", ruleH.DeleteGrayRule)
	gr.GET("/list", ruleH.ListGrayRules)

	// Diff 规则管理
	dr := protected.Group("/diff_rule")
	dr.POST("/create", ruleH.CreateDiffRule)
	dr.POST("/update", ruleH.UpdateDiffRule)
	dr.POST("/update_enable", ruleH.UpdateDiffRuleEnable)
	dr.POST("/delete", ruleH.DeleteDiffRule)
	dr.GET("/list", ruleH.ListDiffRules)

	// Diff 记录与统计查询
	rec := protected.Group("/diff_record")
	rec.GET("/list", recordH.List)
	rec.GET("/detail", recordH.Detail)
	rec.GET("/statistics", recordH.Statistics)

	// 告警规则管理
	ar := protected.Group("/alert-rules")
	ar.POST("/create", alertH.CreateAlertRule)
	ar.POST("/update", alertH.UpdateAlertRule)
	ar.POST("/update-enable", alertH.UpdateAlertRuleEnable)
	ar.POST("/delete", alertH.DeleteAlertRule)
	ar.POST("/list", alertH.ListAlertRules)

	// 告警模板管理
	at := protected.Group("/alert-templates")
	at.POST("/create", alertH.CreateAlertTemplate)
	at.POST("/update", alertH.UpdateAlertTemplate)
	at.POST("/list", alertH.ListAlertTemplates)
}
