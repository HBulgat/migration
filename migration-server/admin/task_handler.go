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
// @Summary      创建迁移任务
// @Description  创建新的接口迁移任务，默认初始阶段为 1（OLD）
// @Tags         migration_task
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      CreateTaskRequest  true  "迁移任务参数"
// @Success      200   {object}  model.Result[model.MigrationTask]
// @Router       /api/v1/migration_task/create [post]
func (h *TaskHandler) Create(c *gin.Context) {
	var req CreateTaskRequest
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
// @Summary      更新迁移任务
// @Tags         migration_task
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      UpdateTaskRequest  true  "更新参数"
// @Success      200   {object}  model.Result[model.MigrationTask]
// @Router       /api/v1/migration_task/update [post]
func (h *TaskHandler) Update(c *gin.Context) {
	var req UpdateTaskRequest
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
// @Summary      切换迁移任务阶段
// @Description  将任务切换至目标阶段（1=OLD .. 7=DECOMMISSIONING_ALL）
// @Tags         migration_task
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      UpdateTaskStatusRequest  true  "目标阶段参数"
// @Success      200   {object}  model.Result[model.MigrationTask]
// @Router       /api/v1/migration_task/update_status [post]
func (h *TaskHandler) UpdateStatus(c *gin.Context) {
	var req UpdateTaskStatusRequest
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
// @Summary      查询单个迁移任务
// @Tags         migration_task
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      TaskKeyRequest  true  "任务标识"
// @Success      200   {object}  model.Result[model.MigrationTask]
// @Router       /api/v1/migration_task/query [post]
func (h *TaskHandler) Query(c *gin.Context) {
	var req TaskKeyRequest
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
// @Summary      删除迁移任务
// @Tags         migration_task
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      TaskKeyRequest  true  "任务标识"
// @Success      200   {object}  model.Result[bool]
// @Router       /api/v1/migration_task/delete [post]
func (h *TaskHandler) Delete(c *gin.Context) {
	var req TaskKeyRequest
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
// @Summary      获取全部迁移任务
// @Tags         migration_task
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  model.Result[[]model.MigrationTask]
// @Router       /api/v1/migration_task/list_all [get]
func (h *TaskHandler) ListAll(c *gin.Context) {
	tasks, err := h.svc.ListAll(c.Request.Context())
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(tasks))
}

// List 按关键词过滤并分页返回迁移任务列表。
// @Summary      分页查询迁移任务列表
// @Tags         migration_task
// @Produce      json
// @Security     BearerAuth
// @Param        migration_key  query     string  false  "关键词子串过滤"
// @Param        page           query     int     false  "页码（默认 1）"
// @Param        page_size      query     int     false  "每页条数（默认 20）"
// @Success      200            {object}  model.Result[model.PageData[model.MigrationTask]]
// @Router       /api/v1/migration_task/list [get]
func (h *TaskHandler) List(c *gin.Context) {
	filtered, err := h.svc.ListFiltered(c.Request.Context(), c.Query("migration_key"))
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	page, pageSize := parsePagination(c)
	c.JSON(http.StatusOK, model.OK(paginateSlice(filtered, page, pageSize)))
}
