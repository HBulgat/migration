package admin

import (
	"github.com/HBulgat/migration-server/middleware"
	"github.com/HBulgat/migration-server/service"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/HBulgat/migration-server/store/recordstore"
	"github.com/gin-gonic/gin"
)

// Deps 封装管理端模块所需的底层存储、CEL 校验器与认证依赖。
type Deps struct {
	ConfigStore    configstore.Store
	RecordStore    recordstore.Store
	CELValidator   service.CELValidator
	TokenBlacklist *middleware.TokenBlacklist
	Auth           AuthConfig
}

// RegisterRoutes 向 Gin 引擎注册全部管理端路由。
func RegisterRoutes(r *gin.Engine, deps Deps) {
	blacklist := deps.TokenBlacklist
	if blacklist == nil {
		blacklist = middleware.NewTokenBlacklist()
	}

	taskSvc := service.NewTaskService(deps.ConfigStore)
	ruleSvc := service.NewRuleService(deps.ConfigStore, deps.CELValidator)
	alertSvc := service.NewAlertService(deps.ConfigStore)
	recordSvc := service.NewRecordService(deps.RecordStore)
	sdkTokenSvc := service.NewSDKTokenService(deps.ConfigStore)

	authH := NewAuthHandler(deps.Auth, blacklist)
	taskH := NewTaskHandler(taskSvc)
	grayH := NewGrayRuleHandler(ruleSvc)
	diffRuleH := NewDiffRuleHandler(ruleSvc)
	recordH := NewRecordHandler(recordSvc)
	alertRuleH := NewAlertRuleHandler(alertSvc)
	alertTplH := NewAlertTemplateHandler(alertSvc)
	sdkTokenH := NewSDKTokenHandler(sdkTokenSvc)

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
	gr.POST("/create", grayH.Create)
	gr.POST("/update", grayH.Update)
	gr.POST("/update_enable", grayH.UpdateEnable)
	gr.POST("/delete", grayH.Delete)
	gr.GET("/list", grayH.List)

	// Diff 规则管理
	dr := protected.Group("/diff_rule")
	dr.POST("/create", diffRuleH.Create)
	dr.POST("/update", diffRuleH.Update)
	dr.POST("/update_enable", diffRuleH.UpdateEnable)
	dr.POST("/delete", diffRuleH.Delete)
	dr.GET("/list", diffRuleH.List)

	// Diff 记录与统计查询
	rec := protected.Group("/diff_record")
	rec.GET("/list", recordH.List)
	rec.GET("/detail", recordH.Detail)
	rec.GET("/statistics", recordH.Statistics)

	// 告警规则管理
	ar := protected.Group("/alert-rules")
	ar.POST("/create", alertRuleH.Create)
	ar.POST("/update", alertRuleH.Update)
	ar.POST("/update-enable", alertRuleH.UpdateEnable)
	ar.POST("/delete", alertRuleH.Delete)
	ar.POST("/list", alertRuleH.List)

	// 告警模板管理
	at := protected.Group("/alert-templates")
	at.POST("/create", alertTplH.Create)
	at.POST("/update", alertTplH.Update)
	at.POST("/list", alertTplH.List)

	// 线上服务 SDK 凭证管理
	st := protected.Group("/sdk_token")
	st.POST("/create", sdkTokenH.Create)
	st.GET("/list", sdkTokenH.List)
	st.POST("/update_enable", sdkTokenH.UpdateEnable)
	st.POST("/delete", sdkTokenH.Delete)
}
