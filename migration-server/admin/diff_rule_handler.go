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
func (h *DiffRuleHandler) UpdateEnable(c *gin.Context) {
	var req struct {
		MigrationKey string `json:"migration_key"`
		RuleID       string `json:"rule_id"`
		Enable       bool   `json:"enable"`
	}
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
func (h *DiffRuleHandler) Delete(c *gin.Context) {
	var req struct {
		MigrationKey string `json:"migration_key"`
		RuleID       string `json:"rule_id"`
	}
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
func (h *DiffRuleHandler) List(c *gin.Context) {
	rules, err := h.svc.ListDiffRules(c.Request.Context(), c.Query("migration_key"))
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(rules))
}
