package admin

import (
	"net/http"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/service"
	"github.com/gin-gonic/gin"
)

// TaskHandler 处理迁移任务的增删改查与 7 阶段状态切换。
type TaskHandler struct {
	svc *service.TaskService
}

// NewTaskHandler 创建迁移任务 HTTP 处理器。
func NewTaskHandler(svc *service.TaskService) *TaskHandler {
	return &TaskHandler{svc: svc}
}

// Create 创建新的迁移任务，默认初始阶段为 1（OLD）。
func (h *TaskHandler) Create(c *gin.Context) {
	var req struct {
		MigrationKey string                    `json:"migration_key"`
		Status       model.MigrationTaskStatus `json:"status"`
		Description  string                    `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	task, err := h.svc.Create(c.Request.Context(), req.MigrationKey, req.Status, req.Description)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(task))
}

// Update 更新迁移任务描述及可选的目标阶段。
func (h *TaskHandler) Update(c *gin.Context) {
	var req struct {
		MigrationKey string                     `json:"migration_key"`
		Status       *model.MigrationTaskStatus `json:"status"`
		Description  *string                    `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	task, err := h.svc.Update(c.Request.Context(), req.MigrationKey, req.Status, req.Description)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(task))
}

// UpdateStatus 切换迁移任务的当前阶段（1-7）。
func (h *TaskHandler) UpdateStatus(c *gin.Context) {
	var req struct {
		MigrationKey string                    `json:"migration_key"`
		Status       model.MigrationTaskStatus `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	task, err := h.svc.UpdateStatus(c.Request.Context(), req.MigrationKey, req.Status)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(task))
}

// Query 按 migration_key 查询单个迁移任务详情。
func (h *TaskHandler) Query(c *gin.Context) {
	var req struct {
		MigrationKey string `json:"migration_key"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	task, err := h.svc.Get(c.Request.Context(), req.MigrationKey)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(task))
}

// Delete 删除指定的迁移任务。
func (h *TaskHandler) Delete(c *gin.Context) {
	var req struct {
		MigrationKey string `json:"migration_key"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	if err := h.svc.Delete(c.Request.Context(), req.MigrationKey); err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(true))
}

// ListAll 返回全部迁移任务列表（不分页）。
func (h *TaskHandler) ListAll(c *gin.Context) {
	tasks, err := h.svc.ListAll(c.Request.Context())
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(tasks))
}

// List 按关键词过滤并分页返回迁移任务列表。
func (h *TaskHandler) List(c *gin.Context) {
	filtered, err := h.svc.ListFiltered(c.Request.Context(), c.Query("migration_key"))
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	page, pageSize := parsePagination(c)
	c.JSON(http.StatusOK, model.OK(paginateSlice(filtered, page, pageSize)))
}
