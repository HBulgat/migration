package admin

import (
	"net/http"
	"time"

	"github.com/HBulgat/migration-server/middleware"
	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/openapi"
	"github.com/HBulgat/migration-server/service"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/HBulgat/migration-server/store/recordstore"
	"github.com/gin-gonic/gin"
)

// Deps 封装管理端模块所需的底层存储、CEL 校验器、OpenAPI 限流与认证依赖。
type Deps struct {
	ConfigStore            configstore.Store
	RecordStore            recordstore.Store
	CELValidator           service.CELValidator
	TokenBlacklist         *middleware.TokenBlacklist
	Auth                   AuthConfig
	OpenAPIRateLimitPerMin int
}

// RegisterRoutes 向 Gin 引擎注册全部管理端路由，并同步在内存中构建实时 OpenAPI 3.0.3 文档。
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

	spec := openapi.NewSpec(
		"Migration 后端接口迁移平台 API",
		"2.0.0",
		"面向微服务重构与渐进式切流的接口迁移管理端 HTTP API（运行时纯内存实时生成，无本地文件依赖）。",
	)

	// 公开只读 OpenAPI 3.0.3 文档端点（纯内存生成 + 按 IP 限流）
	openAPIH := NewOpenAPIHandler(spec)
	openAPILimit := middleware.RateLimitByIP(deps.OpenAPIRateLimitPerMin, time.Minute)
	r.GET("/openapi.json", openAPILimit, openAPIH.ServeJSON)
	r.GET("/openapi.yaml", openAPILimit, openAPIH.ServeYAML)

	// 公开认证接口（挑战码与非明文登录）
	regRoute(r, spec, http.MethodGet, "/api/v1/auth/challenge", authH.Challenge, openapi.Operation{
		Tags: []string{"auth"}, Summary: "获取登录挑战码", Response: model.Result[ChallengeResponse]{},
	})
	regRoute(r, spec, http.MethodPost, "/api/v1/auth/login", authH.Login, openapi.Operation{
		Tags: []string{"auth"}, Summary: "管理员非明文登录", RequestBody: LoginRequest{}, Response: model.Result[LoginResponse]{},
	})

	// 需要 Bearer JWT 鉴权的管理端接口
	protected := r.Group("/api/v1", middleware.JWTWithBlacklist(deps.Auth.JWTSecret, blacklist))

	regGroup(protected, spec, http.MethodPost, "/api/v1", "/auth/logout", authH.Logout, openapi.Operation{
		Tags: []string{"auth"}, Summary: "退出登录并撤销 JWT", RequireAuth: true, Response: model.Result[bool]{},
	})
	regGroup(protected, spec, http.MethodGet, "/api/v1", "/auth/query_current_user", authH.CurrentUser, openapi.Operation{
		Tags: []string{"auth"}, Summary: "查询当前登录管理员信息", RequireAuth: true, Response: model.Result[CurrentUserResponse]{},
	})

	registerTaskAndRuleRoutes(protected, spec, taskH, grayH, diffRuleH)
	registerRecordAlertAndTokenRoutes(protected, spec, recordH, alertRuleH, alertTplH, sdkTokenH)
}

func regRoute(r gin.IRoutes, spec *openapi.Spec, method, path string, h gin.HandlerFunc, op openapi.Operation) {
	r.Handle(method, path, h)
	op.Method = method
	op.Path = path
	spec.Register(op)
}

func regGroup(g *gin.RouterGroup, spec *openapi.Spec, method, prefix, relPath string, h gin.HandlerFunc, op openapi.Operation) {
	g.Handle(method, relPath, h)
	op.Method = method
	op.Path = prefix + relPath
	spec.Register(op)
}
