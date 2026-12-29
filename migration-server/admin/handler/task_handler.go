package handler

import (
	"net/http"
	"strings"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/gin-gonic/gin"
)

// taskHandler 处理迁移任务的增删改查与 7 阶段状态切换。
type TaskHandler struct {
	store configstore.Store
}

func NewTaskHandler(store configstore.Store) *TaskHandler {
	return &TaskHandler{store: store}
}

// Create 创建新的迁移任务，默认初始阶段为 1（OLD）。
func (h *TaskHandler) Create(c *gin.Context) {
	var req struct {
		MigrationKey string                    `json:"migration_key"`
		Status       model.MigrationTaskStatus `json:"status"`
		Description  string                    `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.MigrationKey) == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key is required"))
		return
	}
	status := req.Status
	if status == 0 {
		status = model.StatusOld
	}
	if !status.IsValid() {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "invalid status (must be 1-7)"))
		return
	}
	task := &model.MigrationTask{
		MigrationKey: strings.TrimSpace(req.MigrationKey),
		Status:       status,
		Description:  req.Description,
	}
	if err := h.store.CreateTask(c.Request.Context(), task); err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(task))
}

// Update 更新迁移任务描述及可选的目标阶段。
func (h *TaskHandler) Update(c *gin.Context) {
	var req struct {
		MigrationKey string                    `json:"migration_key"`
		Status       model.MigrationTaskStatus `json:"status"`
		Description  string                    `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.MigrationKey) == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key is required"))
		return
	}
	existing, err := h.store.GetTask(c.Request.Context(), req.MigrationKey)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	if req.Status != 0 {
		if !req.Status.IsValid() {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "invalid status (must be 1-7)"))
			return
		}
		existing.Status = req.Status
	}
	existing.Description = req.Description
	if err := h.store.UpdateTask(c.Request.Context(), existing); err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(existing))
}

// UpdateStatus 切换迁移任务的当前阶段（1-7）。
func (h *TaskHandler) UpdateStatus(c *gin.Context) {
	var req struct {
		MigrationKey string                    `json:"migration_key"`
		Status       model.MigrationTaskStatus `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.MigrationKey) == "" || !req.Status.IsValid() {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "valid migration_key and status (1-7) are required"))
		return
	}
	existing, err := h.store.GetTask(c.Request.Context(), req.MigrationKey)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	existing.Status = req.Status
	if err := h.store.UpdateTask(c.Request.Context(), existing); err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(existing))
}

// Query 按 migration_key 查询单个迁移任务详情。
func (h *TaskHandler) Query(c *gin.Context) {
	var req struct {
		MigrationKey string `json:"migration_key"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key is required"))
		return
	}
	task, err := h.store.GetTask(c.Request.Context(), req.MigrationKey)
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
	if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key is required"))
		return
	}
	if err := h.store.DeleteTask(c.Request.Context(), req.MigrationKey); err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(true))
}

// ListAll 返回全部迁移任务列表（不分页）。
func (h *TaskHandler) ListAll(c *gin.Context) {
	tasks, err := h.store.ListTasks(c.Request.Context())
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(tasks))
}

// List 按关键词过滤并分页返回迁移任务列表。
func (h *TaskHandler) List(c *gin.Context) {
	tasks, err := h.store.ListTasks(c.Request.Context())
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	page, pageSize := parsePagination(c)
	keyword := strings.TrimSpace(c.Query("migration_key"))
	filtered := make([]*model.MigrationTask, 0, len(tasks))
	for _, item := range tasks {
		if keyword != "" && !strings.Contains(item.MigrationKey, keyword) {
			continue
		}
		filtered = append(filtered, item)
	}
	c.JSON(http.StatusOK, model.OK(paginateSlice(filtered, page, pageSize)))
}
