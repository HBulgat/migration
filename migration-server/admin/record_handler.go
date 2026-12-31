package admin

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/service"
	"github.com/HBulgat/migration-server/store/recordstore"
	"github.com/gin-gonic/gin"
)

// RecordHandler 处理 Diff 比对记录检索、详情查看与聚合统计。
type RecordHandler struct {
	svc *service.RecordService
}

// NewRecordHandler 创建 Diff 记录处理器。
func NewRecordHandler(svc *service.RecordService) *RecordHandler {
	return &RecordHandler{svc: svc}
}

// List 按任务、TraceID 与差异状态分页检索 Diff 比对记录。
// @Summary      分页查询 Diff 比对记录
// @Tags         diff_record
// @Produce      json
// @Security     BearerAuth
// @Param        migration_key  query     string  false  "迁移任务标识"
// @Param        trace_id       query     string  false  "链路 TraceID"
// @Param        has_diff       query     string  false  "是否包含差异（true/false）"
// @Param        page           query     int     false  "页码（默认 1）"
// @Param        page_size      query     int     false  "每页条数（默认 20）"
// @Success      200            {object}  model.Result[model.PageData[model.DiffRecord]]
// @Router       /api/v1/diff_record/list [get]
func (h *RecordHandler) List(c *gin.Context) {
	page, pageSize := parsePagination(c)
	filter := recordstore.ListFilter{
		MigrationKey: c.Query("migration_key"),
		TraceID:      c.Query("trace_id"),
		Page:         page,
		PageSize:     pageSize,
	}
	if raw := c.Query("has_diff"); raw != "" {
		b := raw == "1" || strings.EqualFold(raw, "true")
		filter.HasDiff = &b
	}
	res, err := h.svc.List(c.Request.Context(), filter)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(model.PageData[*model.DiffRecord]{
		Total:    res.Total,
		Page:     page,
		PageSize: pageSize,
		Records:  res.Records,
	}))
}

// Detail 按主键 ID 查询单条 Diff 记录的完整新旧响应与差异明细。
// @Summary      查询单条 Diff 记录详情
// @Tags         diff_record
// @Produce      json
// @Security     BearerAuth
// @Param        id   query     int  true  "Diff 记录主键 ID"
// @Success      200  {object}  model.Result[model.DiffRecord]
// @Router       /api/v1/diff_record/detail [get]
func (h *RecordHandler) Detail(c *gin.Context) {
	id, err := strconv.ParseInt(c.Query("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "valid id is required"))
		return
	}
	record, err := h.svc.Detail(c.Request.Context(), id)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(record))
}

// Statistics 按任务与时间范围汇总比对次数、差异率与新旧接口平均耗时。
// @Summary      查询 Diff 聚合统计
// @Tags         diff_record
// @Produce      json
// @Security     BearerAuth
// @Param        migration_key  query     string  false  "迁移任务标识（留空查全局）"
// @Param        start_time     query     string  false  "RFC3339 起始时间"
// @Param        end_time       query     string  false  "RFC3339 结束时间"
// @Success      200            {object}  model.Result[recordstore.Statistics]
// @Router       /api/v1/diff_record/statistics [get]
func (h *RecordHandler) Statistics(c *gin.Context) {
	key := c.Query("migration_key")
	var start, end time.Time
	if raw := c.Query("start_time"); raw != "" {
		if t, err := time.Parse(time.RFC3339, raw); err == nil {
			start = t
		}
	}
	if raw := c.Query("end_time"); raw != "" {
		if t, err := time.Parse(time.RFC3339, raw); err == nil {
			end = t
		}
	}
	stats, err := h.svc.Statistics(c.Request.Context(), key, start, end)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(stats))
}
