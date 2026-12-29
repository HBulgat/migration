package handler

import (
	"net/http"

	"github.com/HBulgat/migration-server/diff"
	"github.com/HBulgat/migration-server/model"
	"github.com/gin-gonic/gin"
)

// DiffHandler 处理业务 SDK 上报的单条与批量 Diff 比对请求。
type DiffHandler struct {
	service *diff.Service
}

// NewDiffHandler 创建 Diff 上报处理器。
func NewDiffHandler(service *diff.Service) *DiffHandler {
	return &DiffHandler{service: service}
}

// Execute 执行单条新旧响应的 Diff 比对与落库。
func (h *DiffHandler) Execute(c *gin.Context) {
	var req diff.ExecuteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	res, err := h.service.Execute(c.Request.Context(), &req)
	if err != nil {
		code := model.CodeInternalError
		if diff.IsInvalidParam(err) {
			code = model.CodeBadRequest
		}
		c.JSON(http.StatusOK, model.Fail(code, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.OK(res))
}

// ExecuteBatch 并发执行一批 Diff 比对请求。
func (h *DiffHandler) ExecuteBatch(c *gin.Context) {
	var reqs []*diff.ExecuteRequest
	if err := c.ShouldBindJSON(&reqs); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	res, err := h.service.ExecuteBatch(c.Request.Context(), reqs)
	if err != nil {
		code := model.CodeInternalError
		if diff.IsInvalidParam(err) {
			code = model.CodeBadRequest
		}
		c.JSON(http.StatusOK, model.Fail(code, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.OK(res))
}
