package admin

import (
	"net/http"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/openapi"
	"github.com/HBulgat/migration-server/store/recordstore"
	"github.com/gin-gonic/gin"
)

func registerTaskAndRuleRoutes(protected *gin.RouterGroup, spec *openapi.Spec, taskH *TaskHandler, grayH *GrayRuleHandler, diffRuleH *DiffRuleHandler) {
	// 迁移任务管理
	t := protected.Group("/migration_task")
	regGroup(t, spec, http.MethodPost, "/api/v1/migration_task", "/create", taskH.Create, openapi.Operation{
		Tags: []string{"migration_task"}, Summary: "创建迁移任务", RequireAuth: true,
		RequestBody: CreateTaskRequest{}, Response: model.Result[model.MigrationTask]{},
	})
	regGroup(t, spec, http.MethodPost, "/api/v1/migration_task", "/update", taskH.Update, openapi.Operation{
		Tags: []string{"migration_task"}, Summary: "更新迁移任务", RequireAuth: true,
		RequestBody: UpdateTaskRequest{}, Response: model.Result[model.MigrationTask]{},
	})
	regGroup(t, spec, http.MethodPost, "/api/v1/migration_task", "/update_status", taskH.UpdateStatus, openapi.Operation{
		Tags: []string{"migration_task"}, Summary: "切换迁移任务阶段", RequireAuth: true,
		RequestBody: UpdateTaskStatusRequest{}, Response: model.Result[model.MigrationTask]{},
	})
	regGroup(t, spec, http.MethodPost, "/api/v1/migration_task", "/query", taskH.Query, openapi.Operation{
		Tags: []string{"migration_task"}, Summary: "查询单个迁移任务", RequireAuth: true,
		RequestBody: TaskKeyRequest{}, Response: model.Result[model.MigrationTask]{},
	})
	regGroup(t, spec, http.MethodPost, "/api/v1/migration_task", "/delete", taskH.Delete, openapi.Operation{
		Tags: []string{"migration_task"}, Summary: "删除迁移任务", RequireAuth: true,
		RequestBody: TaskKeyRequest{}, Response: model.Result[bool]{},
	})
	regGroup(t, spec, http.MethodGet, "/api/v1/migration_task", "/list_all", taskH.ListAll, openapi.Operation{
		Tags: []string{"migration_task"}, Summary: "获取全部迁移任务", RequireAuth: true,
		Response: model.Result[[]model.MigrationTask]{},
	})
	regGroup(t, spec, http.MethodGet, "/api/v1/migration_task", "/list", taskH.List, openapi.Operation{
		Tags: []string{"migration_task"}, Summary: "分页查询迁移任务列表", RequireAuth: true,
		QueryParams: []openapi.QueryParam{
			{Name: "migration_key", Type: "string", Description: "关键词子串过滤"},
			{Name: "page", Type: "integer", Description: "页码（默认 1）"},
			{Name: "page_size", Type: "integer", Description: "每页条数（默认 20）"},
		},
		Response: model.Result[model.PageData[model.MigrationTask]]{},
	})

	// 灰度规则管理
	gr := protected.Group("/gray_rule")
	regGroup(gr, spec, http.MethodPost, "/api/v1/gray_rule", "/create", grayH.Create, openapi.Operation{
		Tags: []string{"gray_rule"}, Summary: "创建灰度规则", RequireAuth: true,
		RequestBody: model.GrayRule{}, Response: model.Result[model.GrayRule]{},
	})
	regGroup(gr, spec, http.MethodPost, "/api/v1/gray_rule", "/update", grayH.Update, openapi.Operation{
		Tags: []string{"gray_rule"}, Summary: "更新灰度规则", RequireAuth: true,
		RequestBody: model.GrayRule{}, Response: model.Result[model.GrayRule]{},
	})
	regGroup(gr, spec, http.MethodPost, "/api/v1/gray_rule", "/update_enable", grayH.UpdateEnable, openapi.Operation{
		Tags: []string{"gray_rule"}, Summary: "启停灰度规则", RequireAuth: true,
		RequestBody: RuleEnableRequest{}, Response: model.Result[model.GrayRule]{},
	})
	regGroup(gr, spec, http.MethodPost, "/api/v1/gray_rule", "/delete", grayH.Delete, openapi.Operation{
		Tags: []string{"gray_rule"}, Summary: "删除灰度规则", RequireAuth: true,
		RequestBody: RuleDeleteRequest{}, Response: model.Result[bool]{},
	})
	regGroup(gr, spec, http.MethodGet, "/api/v1/gray_rule", "/list", grayH.List, openapi.Operation{
		Tags: []string{"gray_rule"}, Summary: "查询灰度规则列表", RequireAuth: true,
		QueryParams: []openapi.QueryParam{{Name: "migration_key", Type: "string", Required: true, Description: "迁移任务标识"}},
		Response:    model.Result[[]model.GrayRule]{},
	})

	// Diff 规则管理
	dr := protected.Group("/diff_rule")
	regGroup(dr, spec, http.MethodPost, "/api/v1/diff_rule", "/create", diffRuleH.Create, openapi.Operation{
		Tags: []string{"diff_rule"}, Summary: "创建 Diff 规则", RequireAuth: true,
		RequestBody: model.DiffRule{}, Response: model.Result[model.DiffRule]{},
	})
	regGroup(dr, spec, http.MethodPost, "/api/v1/diff_rule", "/update", diffRuleH.Update, openapi.Operation{
		Tags: []string{"diff_rule"}, Summary: "更新 Diff 规则", RequireAuth: true,
		RequestBody: model.DiffRule{}, Response: model.Result[model.DiffRule]{},
	})
	regGroup(dr, spec, http.MethodPost, "/api/v1/diff_rule", "/update_enable", diffRuleH.UpdateEnable, openapi.Operation{
		Tags: []string{"diff_rule"}, Summary: "启停 Diff 规则", RequireAuth: true,
		RequestBody: RuleEnableRequest{}, Response: model.Result[model.DiffRule]{},
	})
	regGroup(dr, spec, http.MethodPost, "/api/v1/diff_rule", "/delete", diffRuleH.Delete, openapi.Operation{
		Tags: []string{"diff_rule"}, Summary: "删除 Diff 规则", RequireAuth: true,
		RequestBody: RuleDeleteRequest{}, Response: model.Result[bool]{},
	})
	regGroup(dr, spec, http.MethodGet, "/api/v1/diff_rule", "/list", diffRuleH.List, openapi.Operation{
		Tags: []string{"diff_rule"}, Summary: "查询 Diff 规则列表", RequireAuth: true,
		QueryParams: []openapi.QueryParam{{Name: "migration_key", Type: "string", Required: true, Description: "迁移任务标识"}},
		Response:    model.Result[[]model.DiffRule]{},
	})
}

func registerRecordAlertAndTokenRoutes(protected *gin.RouterGroup, spec *openapi.Spec, recordH *RecordHandler, alertRuleH *AlertRuleHandler, alertTplH *AlertTemplateHandler, sdkTokenH *SDKTokenHandler) {
	// Diff 记录与统计查询
	rec := protected.Group("/diff_record")
	regGroup(rec, spec, http.MethodGet, "/api/v1/diff_record", "/list", recordH.List, openapi.Operation{
		Tags: []string{"diff_record"}, Summary: "分页查询 Diff 比对记录", RequireAuth: true,
		QueryParams: []openapi.QueryParam{
			{Name: "migration_key", Type: "string", Description: "迁移任务标识"},
			{Name: "trace_id", Type: "string", Description: "链路 TraceID"},
			{Name: "has_diff", Type: "string", Description: "是否包含差异（true/false）"},
			{Name: "page", Type: "integer", Description: "页码"},
			{Name: "page_size", Type: "integer", Description: "每页条数"},
		},
		Response: model.Result[model.PageData[model.DiffRecord]]{},
	})
	regGroup(rec, spec, http.MethodGet, "/api/v1/diff_record", "/detail", recordH.Detail, openapi.Operation{
		Tags: []string{"diff_record"}, Summary: "查询单条 Diff 记录详情", RequireAuth: true,
		QueryParams: []openapi.QueryParam{{Name: "id", Type: "integer", Required: true, Description: "记录主键 ID"}},
		Response:    model.Result[model.DiffRecord]{},
	})
	regGroup(rec, spec, http.MethodGet, "/api/v1/diff_record", "/statistics", recordH.Statistics, openapi.Operation{
		Tags: []string{"diff_record"}, Summary: "查询 Diff 聚合统计", RequireAuth: true,
		QueryParams: []openapi.QueryParam{
			{Name: "migration_key", Type: "string", Description: "迁移任务标识（留空查全局）"},
			{Name: "start_time", Type: "string", Description: "RFC3339 起始时间"},
			{Name: "end_time", Type: "string", Description: "RFC3339 结束时间"},
		},
		Response: model.Result[recordstore.Statistics]{},
	})

	// 告警规则管理
	ar := protected.Group("/alert-rules")
	regGroup(ar, spec, http.MethodPost, "/api/v1/alert-rules", "/create", alertRuleH.Create, openapi.Operation{
		Tags: []string{"alert_rule"}, Summary: "创建告警规则", RequireAuth: true,
		RequestBody: model.AlertRule{}, Response: model.Result[model.AlertRule]{},
	})
	regGroup(ar, spec, http.MethodPost, "/api/v1/alert-rules", "/update", alertRuleH.Update, openapi.Operation{
		Tags: []string{"alert_rule"}, Summary: "更新告警规则", RequireAuth: true,
		RequestBody: model.AlertRule{}, Response: model.Result[model.AlertRule]{},
	})
	regGroup(ar, spec, http.MethodPost, "/api/v1/alert-rules", "/update-enable", alertRuleH.UpdateEnable, openapi.Operation{
		Tags: []string{"alert_rule"}, Summary: "启停告警规则", RequireAuth: true,
		RequestBody: RuleEnableRequest{}, Response: model.Result[model.AlertRule]{},
	})
	regGroup(ar, spec, http.MethodPost, "/api/v1/alert-rules", "/delete", alertRuleH.Delete, openapi.Operation{
		Tags: []string{"alert_rule"}, Summary: "删除告警规则", RequireAuth: true,
		RequestBody: RuleDeleteRequest{}, Response: model.Result[bool]{},
	})
	regGroup(ar, spec, http.MethodPost, "/api/v1/alert-rules", "/list", alertRuleH.List, openapi.Operation{
		Tags: []string{"alert_rule"}, Summary: "查询告警规则列表", RequireAuth: true,
		RequestBody: AlertRuleListRequest{}, Response: model.Result[[]model.AlertRule]{},
	})

	// 告警模板管理
	at := protected.Group("/alert-templates")
	regGroup(at, spec, http.MethodPost, "/api/v1/alert-templates", "/create", alertTplH.Create, openapi.Operation{
		Tags: []string{"alert_template"}, Summary: "创建告警模板", RequireAuth: true,
		RequestBody: model.AlertTemplate{}, Response: model.Result[model.AlertTemplate]{},
	})
	regGroup(at, spec, http.MethodPost, "/api/v1/alert-templates", "/update", alertTplH.Update, openapi.Operation{
		Tags: []string{"alert_template"}, Summary: "更新告警模板", RequireAuth: true,
		RequestBody: model.AlertTemplate{}, Response: model.Result[model.AlertTemplate]{},
	})
	regGroup(at, spec, http.MethodPost, "/api/v1/alert-templates", "/list", alertTplH.List, openapi.Operation{
		Tags: []string{"alert_template"}, Summary: "查询告警模板列表", RequireAuth: true,
		Response: model.Result[[]model.AlertTemplate]{},
	})

	// 线上服务 SDK 凭证管理
	st := protected.Group("/sdk_token")
	regGroup(st, spec, http.MethodPost, "/api/v1/sdk_token", "/create", sdkTokenH.Create, openapi.Operation{
		Tags: []string{"sdk_token"}, Summary: "签发线上服务 SDK 凭证", RequireAuth: true,
		RequestBody: CreateSDKTokenRequest{}, Response: model.Result[model.SDKTokenCreateResult]{},
	})
	regGroup(st, spec, http.MethodGet, "/api/v1/sdk_token", "/list", sdkTokenH.List, openapi.Operation{
		Tags: []string{"sdk_token"}, Summary: "查询 SDK 凭证列表", RequireAuth: true,
		Response: model.Result[[]model.SDKToken]{},
	})
	regGroup(st, spec, http.MethodPost, "/api/v1/sdk_token", "/update_enable", sdkTokenH.UpdateEnable, openapi.Operation{
		Tags: []string{"sdk_token"}, Summary: "启停 SDK 凭证", RequireAuth: true,
		RequestBody: SDKTokenEnableRequest{}, Response: model.Result[model.SDKToken]{},
	})
	regGroup(st, spec, http.MethodPost, "/api/v1/sdk_token", "/delete", sdkTokenH.Delete, openapi.Operation{
		Tags: []string{"sdk_token"}, Summary: "吊销删除 SDK 凭证", RequireAuth: true,
		RequestBody: SDKTokenDeleteRequest{}, Response: model.Result[bool]{},
	})
}
