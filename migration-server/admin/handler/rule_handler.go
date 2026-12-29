package handler

import (
	"net/http"

	"github.com/HBulgat/migration-server/diff"
	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/HBulgat/migration-server/utils"
	"github.com/gin-gonic/gin"
)

// ruleHandler 处理灰度规则与 Diff 规则的增删改查及启停控制。
type RuleHandler struct {
	store      configstore.Store
	diffEngine *diff.Engine
}

func NewRuleHandler(store configstore.Store, engine *diff.Engine) *RuleHandler {
	return &RuleHandler{store: store, diffEngine: engine}
}

// CreateGrayRule 创建灰度规则。
func (h *RuleHandler) CreateGrayRule(c *gin.Context) {
	var req model.GrayRule
	if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.RuleType == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and rule_type are required"))
		return
	}
	if req.RuleID == "" {
		req.RuleID = utils.NewID("gr")
	}
	if err := h.store.CreateGrayRule(c.Request.Context(), &req); err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(&req))
}

// UpdateGrayRule 更新灰度规则内容。
func (h *RuleHandler) UpdateGrayRule(c *gin.Context) {
	var req model.GrayRule
	if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.RuleID == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and rule_id are required"))
		return
	}
	if err := h.store.UpdateGrayRule(c.Request.Context(), &req); err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(&req))
}

// UpdateGrayRuleEnable 切换指定灰度规则的启用状态。
func (h *RuleHandler) UpdateGrayRuleEnable(c *gin.Context) {
	var req struct {
		MigrationKey string `json:"migration_key"`
		RuleID       string `json:"rule_id"`
		Enable       bool   `json:"enable"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.RuleID == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and rule_id are required"))
		return
	}
	rules, err := h.store.ListGrayRules(c.Request.Context(), req.MigrationKey)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	for _, r := range rules {
		if r.RuleID == req.RuleID {
			r.Enable = req.Enable
			if err := h.store.UpdateGrayRule(c.Request.Context(), r); err != nil {
				writeStoreErr(c, err)
				return
			}
			c.JSON(http.StatusOK, model.OK(r))
			return
		}
	}
	c.JSON(http.StatusOK, model.Fail(model.CodeNotFound, "gray rule not found"))
}

// DeleteGrayRule 删除指定的灰度规则。
func (h *RuleHandler) DeleteGrayRule(c *gin.Context) {
	var req struct {
		MigrationKey string `json:"migration_key"`
		RuleID       string `json:"rule_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.RuleID == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and rule_id are required"))
		return
	}
	if err := h.store.DeleteGrayRule(c.Request.Context(), req.MigrationKey, req.RuleID); err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(true))
}

// ListGrayRules 查询指定任务的灰度规则列表。
func (h *RuleHandler) ListGrayRules(c *gin.Context) {
	key := c.Query("migration_key")
	rules, err := h.store.ListGrayRules(c.Request.Context(), key)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(rules))
}

// CreateDiffRule 创建 Diff 规则（若为 SCRIPT 类型则先校验 CEL 语法）。
func (h *RuleHandler) CreateDiffRule(c *gin.Context) {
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

// UpdateDiffRule 更新 Diff 规则（若为 SCRIPT 类型则校验 CEL 语法）。
func (h *RuleHandler) UpdateDiffRule(c *gin.Context) {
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

// UpdateDiffRuleEnable 切换指定 Diff 规则的启用状态。
func (h *RuleHandler) UpdateDiffRuleEnable(c *gin.Context) {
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

// DeleteDiffRule 删除指定的 Diff 规则。
func (h *RuleHandler) DeleteDiffRule(c *gin.Context) {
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

// ListDiffRules 查询指定任务的 Diff 规则列表。
func (h *RuleHandler) ListDiffRules(c *gin.Context) {
	key := c.Query("migration_key")
	rules, err := h.store.ListDiffRules(c.Request.Context(), key)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(rules))
}
