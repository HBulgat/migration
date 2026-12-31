package admin

import (
	"net/http"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/service"
	"github.com/gin-gonic/gin"
)

// DiffRuleHandler 处理 Diff 规则的增删改查、启停控制及 CEL 语法校验。
type DiffRuleHandler struct {
	svc *service.RuleService
}

// NewDiffRuleHandler 创建 Diff 规则处理器。
func NewDiffRuleHandler(svc *service.RuleService) *DiffRuleHandler {
	return &DiffRuleHandler{svc: svc}
}

// Create 创建 Diff 规则（若为 SCRIPT 类型则先校验 CEL 语法）。
// @Summary      创建 Diff 规则
// @Tags         diff_rule
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      model.DiffRule  true  "Diff 规则配置"
// @Success      200   {object}  model.Result[model.DiffRule]
// @Router       /api/v1/diff_rule/create [post]
func (h *DiffRuleHandler) Create(c *gin.Context) {
	var req model.DiffRule
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	rule, err := h.svc.CreateDiffRule(c.Request.Context(), &req)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(rule))
}

// Update 更新 Diff 规则（若为 SCRIPT 类型则校验 CEL 语法）。
// @Summary      更新 Diff 规则
// @Tags         diff_rule
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      model.DiffRule  true  "Diff 规则配置"
// @Success      200   {object}  model.Result[model.DiffRule]
// @Router       /api/v1/diff_rule/update [post]
func (h *DiffRuleHandler) Update(c *gin.Context) {
	var req model.DiffRule
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	rule, err := h.svc.UpdateDiffRule(c.Request.Context(), &req)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(rule))
}

// UpdateEnable 切换指定 Diff 规则的启用状态。
// @Summary      启停 Diff 规则
// @Tags         diff_rule
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      RuleEnableRequest  true  "启停参数"
// @Success      200   {object}  model.Result[model.DiffRule]
// @Router       /api/v1/diff_rule/update_enable [post]
func (h *DiffRuleHandler) UpdateEnable(c *gin.Context) {
	var req RuleEnableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	rule, err := h.svc.UpdateDiffRuleEnable(c.Request.Context(), req.MigrationKey, req.RuleID, req.Enable)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(rule))
}

// Delete 删除指定的 Diff 规则。
// @Summary      删除 Diff 规则
// @Tags         diff_rule
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      RuleDeleteRequest  true  "删除参数"
// @Success      200   {object}  model.Result[bool]
// @Router       /api/v1/diff_rule/delete [post]
func (h *DiffRuleHandler) Delete(c *gin.Context) {
	var req RuleDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	if err := h.svc.DeleteDiffRule(c.Request.Context(), req.MigrationKey, req.RuleID); err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(true))
}

// List 查询指定任务的 Diff 规则列表。
// @Summary      查询 Diff 规则列表
// @Tags         diff_rule
// @Produce      json
// @Security     BearerAuth
// @Param        migration_key  query     string  true  "迁移任务标识"
// @Success      200            {object}  model.Result[[]model.DiffRule]
// @Router       /api/v1/diff_rule/list [get]
func (h *DiffRuleHandler) List(c *gin.Context) {
	rules, err := h.svc.ListDiffRules(c.Request.Context(), c.Query("migration_key"))
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(rules))
}
