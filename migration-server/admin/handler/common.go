package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/HBulgat/migration-server/model"
	"github.com/gin-gonic/gin"
)

// AuthConfig 定义管理端登录认证配置。
type AuthConfig struct {
	Username      string
	Password      string
	DisplayName   string
	JWTSecret     string
	JWTExpiration time.Duration
}

// writeStoreErr 将存储层领域错误映射为统一的业务错误码响应。
func writeStoreErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, model.ErrNotFound):
		c.JSON(http.StatusOK, model.Fail(model.CodeNotFound, err.Error()))
	case errors.Is(err, model.ErrAlreadyExists):
		c.JSON(http.StatusOK, model.Fail(model.CodeConflict, err.Error()))
	case errors.Is(err, model.ErrInvalidParam):
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
	default:
		c.JSON(http.StatusOK, model.Fail(model.CodeInternalError, err.Error()))
	}
}

// parsePagination 解析并限制分页参数（每页最大 200 条）。
func parsePagination(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}
	return page, pageSize
}

// paginateSlice 对内存切片执行标准分页切片。
func paginateSlice[T any](items []T, page, pageSize int) model.PageData[T] {
	total := int64(len(items))
	start := (page - 1) * pageSize
	if start >= len(items) {
		return model.PageData[T]{Total: total, Page: page, PageSize: pageSize, Records: []T{}}
	}
	end := start + pageSize
	if end > len(items) {
		end = len(items)
	}
	return model.PageData[T]{Total: total, Page: page, PageSize: pageSize, Records: items[start:end]}
}
