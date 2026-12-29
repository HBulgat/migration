package handler

import (
	"net/http"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/HBulgat/migration-server/utils"
	"github.com/gin-gonic/gin"
)

// GrayRuleHandler 处理灰度规则的增删改查与启停控制。
type GrayRuleHandler struct {
	store configstore.Store
}

// NewGrayRuleHandler 创建灰度规则处理器。
func NewGrayRuleHandler(store configstore.Store) *GrayRuleHandler {
	return &GrayRuleHandler{store: store}
}

// Create 创建灰度规则。
func (h *GrayRuleHandler) Create(c *gin.Context) {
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

// Update 更新灰度规则内容。
func (h *GrayRuleHandler) Update(c *gin.Context) {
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

// UpdateEnable 切换指定灰度规则的启用状态。
func (h *GrayRuleHandler) UpdateEnable(c *gin.Context) {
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

// Delete 删除指定的灰度规则。
func (h *GrayRuleHandler) Delete(c *gin.Context) {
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

// List 查询指定任务的灰度规则列表。
func (h *GrayRuleHandler) List(c *gin.Context) {
	key := c.Query("migration_key")
	rules, err := h.store.ListGrayRules(c.Request.Context(), key)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(rules))
}
