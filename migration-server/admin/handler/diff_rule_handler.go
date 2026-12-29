package handler

import (
	"net/http"

	"github.com/HBulgat/migration-server/diff"
	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/HBulgat/migration-server/utils"
	"github.com/gin-gonic/gin"
)

// DiffRuleHandler 处理 Diff 规则的增删改查、启停控制及 CEL 语法校验。
type DiffRuleHandler struct {
	store      configstore.Store
	diffEngine *diff.Engine
}

// NewDiffRuleHandler 创建 Diff 规则处理器。
func NewDiffRuleHandler(store configstore.Store, engine *diff.Engine) *DiffRuleHandler {
	return &DiffRuleHandler{store: store, diffEngine: engine}
}

// Create 创建 Diff 规则（若为 SCRIPT 类型则先校验 CEL 语法）。
func (h *DiffRuleHandler) Create(c *gin.Context) {
	var req model.DiffRule
	if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.RuleType == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and rule_type are required"))
		return
	}
	if req.RuleType == model.DiffRuleScript && h.diffEngine != nil {
		if err := h.diffEngine.ValidateCEL(req.RuleValue); err != nil {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "invalid CEL expression: "+err.Error()))
			return
		}
	}
	if req.RuleID == "" {
		req.RuleID = utils.NewID("dr")
	}
	if err := h.store.CreateDiffRule(c.Request.Context(), &req); err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(&req))
}

// Update 更新 Diff 规则（若为 SCRIPT 类型则校验 CEL 语法）。
func (h *DiffRuleHandler) Update(c *gin.Context) {
	var req model.DiffRule
	if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.RuleID == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and rule_id are required"))
		return
	}
	if req.RuleType == model.DiffRuleScript && h.diffEngine != nil {
		if err := h.diffEngine.ValidateCEL(req.RuleValue); err != nil {
			c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "invalid CEL expression: "+err.Error()))
			return
		}
	}
	if err := h.store.UpdateDiffRule(c.Request.Context(), &req); err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(&req))
}

// UpdateEnable 切换指定 Diff 规则的启用状态。
func (h *DiffRuleHandler) UpdateEnable(c *gin.Context) {
	var req struct {
		MigrationKey string `json:"migration_key"`
		RuleID       string `json:"rule_id"`
		Enable       bool   `json:"enable"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.RuleID == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and rule_id are required"))
		return
	}
	rules, err := h.store.ListDiffRules(c.Request.Context(), req.MigrationKey)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	for _, r := range rules {
		if r.RuleID == req.RuleID {
			r.Enable = req.Enable
			if err := h.store.UpdateDiffRule(c.Request.Context(), r); err != nil {
				writeStoreErr(c, err)
				return
			}
			c.JSON(http.StatusOK, model.OK(r))
			return
		}
	}
	c.JSON(http.StatusOK, model.Fail(model.CodeNotFound, "diff rule not found"))
}

// Delete 删除指定的 Diff 规则。
func (h *DiffRuleHandler) Delete(c *gin.Context) {
	var req struct {
		MigrationKey string `json:"migration_key"`
		RuleID       string `json:"rule_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.RuleID == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and rule_id are required"))
		return
	}
	if err := h.store.DeleteDiffRule(c.Request.Context(), req.MigrationKey, req.RuleID); err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(true))
}

// List 查询指定任务的 Diff 规则列表。
func (h *DiffRuleHandler) List(c *gin.Context) {
	key := c.Query("migration_key")
	rules, err := h.store.ListDiffRules(c.Request.Context(), key)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(rules))
}
