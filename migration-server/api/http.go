package api

import (
	"errors"
	"net/http"

	"github.com/HBulgat/migration-server/diff"
	"github.com/HBulgat/migration-server/middleware"
	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/gin-gonic/gin"
)

// Deps holds dependencies for the SDK-facing high-speed API layer (HTTP now, extensible to RPC/gRPC).
type Deps struct {
	ConfigStore   configstore.Store
	DiffService   *diff.Service
	InternalToken string
}

// RegisterHTTP mounts SDK-facing configuration query and diff ingestion endpoints.
func RegisterHTTP(r *gin.Engine, deps Deps) {
	auth := middleware.InternalToken(deps.InternalToken)

	if deps.ConfigStore != nil {
		sdk := r.Group("/api/internal/sdk", auth)
		sdk.POST("/migration_task/query", func(c *gin.Context) {
			var req struct {
				MigrationKey string `json:"migration_key"`
			}
			if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" {
				c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key is required"))
				return
			}
			task, err := deps.ConfigStore.GetTask(c.Request.Context(), req.MigrationKey)
			if err != nil {
				if errors.Is(err, model.ErrNotFound) {
					c.JSON(http.StatusOK, model.Fail(model.CodeNotFound, "migration task not found"))
					return
				}
				c.JSON(http.StatusOK, model.Fail(model.CodeInternalError, err.Error()))
				return
			}
			c.JSON(http.StatusOK, model.OK(task))
		})

		sdk.GET("/gray_rule/list", func(c *gin.Context) {
			key := c.Query("migration_key")
			if key == "" {
				c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key is required"))
				return
			}
			rules, err := deps.ConfigStore.ListGrayRules(c.Request.Context(), key)
			if err != nil {
				c.JSON(http.StatusOK, model.Fail(model.CodeInternalError, err.Error()))
				return
			}
			if rules == nil {
				rules = []*model.GrayRule{}
			}
			c.JSON(http.StatusOK, model.OK(rules))
		})
	}

	if deps.DiffService != nil {
		diffGroup := r.Group("/api/v1/diff", auth)
		diffGroup.POST("", func(c *gin.Context) {
			var req diff.ExecuteRequest
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
				return
			}
			res, err := deps.DiffService.Execute(c.Request.Context(), &req)
			if err != nil {
				code := model.CodeInternalError
				if diff.IsInvalidParam(err) {
					code = model.CodeBadRequest
				}
				c.JSON(http.StatusOK, model.Fail(code, err.Error()))
				return
			}
			c.JSON(http.StatusOK, model.OK(res))
		})

		diffGroup.POST("/batch", func(c *gin.Context) {
			var reqs []*diff.ExecuteRequest
			if err := c.ShouldBindJSON(&reqs); err != nil {
				c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
				return
			}
			res, err := deps.DiffService.ExecuteBatch(c.Request.Context(), reqs)
			if err != nil {
				code := model.CodeInternalError
				if diff.IsInvalidParam(err) {
					code = model.CodeBadRequest
				}
				c.JSON(http.StatusOK, model.Fail(code, err.Error()))
				return
			}
			c.JSON(http.StatusOK, model.OK(res))
		})
	}
}
