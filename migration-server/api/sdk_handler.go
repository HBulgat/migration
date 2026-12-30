package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/HBulgat/migration-server/model"
	"github.com/gin-gonic/gin"
)

// SDKConfigReader 定义 SDK 高速查询所需的最小只读存储接口。
type SDKConfigReader interface {
	GetTask(ctx context.Context, migrationKey string) (*model.MigrationTask, error)
	ListGrayRules(ctx context.Context, migrationKey string) ([]*model.GrayRule, error)
}

// SDKHandler 处理业务 SDK 拉取迁移任务状态与灰度规则的高频只读请求。
type SDKHandler struct {
	store SDKConfigReader
}

// NewSDKHandler 创建 SDK 配置查询处理器。
func NewSDKHandler(store SDKConfigReader) *SDKHandler {
	return &SDKHandler{store: store}
}

// QueryTask 按 migration_key 查询迁移任务当前阶段。
func (h *SDKHandler) QueryTask(c *gin.Context) {
	var req struct {
		MigrationKey string `json:"migration_key"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key is required"))
		return
	}
	task, err := h.store.GetTask(c.Request.Context(), req.MigrationKey)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			c.JSON(http.StatusOK, model.Fail(model.CodeNotFound, "migration task not found"))
			return
		}
		c.JSON(http.StatusOK, model.Fail(model.CodeInternalError, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.OK(task))
}

// ListGrayRules 按 migration_key 返回启用的灰度规则列表。
func (h *SDKHandler) ListGrayRules(c *gin.Context) {
	key := c.Query("migration_key")
	if key == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key is required"))
		return
	}
	rules, err := h.store.ListGrayRules(c.Request.Context(), key)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeInternalError, err.Error()))
		return
	}
	if rules == nil {
		rules = []*model.GrayRule{}
	}
	c.JSON(http.StatusOK, model.OK(rules))
}
