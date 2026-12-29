package handler

import (
	"net/http"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/HBulgat/migration-server/utils"
	"github.com/gin-gonic/gin"
)

// AlertRuleHandler 处理告警规则的增删改查与启停控制。
type AlertRuleHandler struct {
	store configstore.Store
}

// NewAlertRuleHandler 创建告警规则处理器。
func NewAlertRuleHandler(store configstore.Store) *AlertRuleHandler {
	return &AlertRuleHandler{store: store}
}

// Create 创建告警规则。
func (h *AlertRuleHandler) Create(c *gin.Context) {
	var req model.AlertRule
	if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.Name == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and name are required"))
		return
	}
	if req.RuleID == "" {
		req.RuleID = utils.NewID("ar")
	}
	if err := h.store.CreateAlertRule(c.Request.Context(), &req); err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(&req))
}

// Update 更新告警规则配置。
func (h *AlertRuleHandler) Update(c *gin.Context) {
	var req model.AlertRule
	if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.RuleID == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and rule_id are required"))
		return
	}
	if err := h.store.UpdateAlertRule(c.Request.Context(), &req); err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(&req))
}

// UpdateEnable 切换告警规则的启用状态。
func (h *AlertRuleHandler) UpdateEnable(c *gin.Context) {
	var req struct {
		MigrationKey string `json:"migration_key"`
		RuleID       string `json:"rule_id"`
		Enable       bool   `json:"enable"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.RuleID == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and rule_id are required"))
		return
	}
	rules, err := h.store.ListAlertRules(c.Request.Context(), req.MigrationKey)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	for _, r := range rules {
		if r.RuleID == req.RuleID {
			r.Enable = req.Enable
			if err := h.store.UpdateAlertRule(c.Request.Context(), r); err != nil {
				writeStoreErr(c, err)
				return
			}
			c.JSON(http.StatusOK, model.OK(r))
			return
		}
	}
	c.JSON(http.StatusOK, model.Fail(model.CodeNotFound, "alert rule not found"))
}

// Delete 删除指定的告警规则。
func (h *AlertRuleHandler) Delete(c *gin.Context) {
	var req struct {
		MigrationKey string `json:"migration_key"`
		RuleID       string `json:"rule_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.MigrationKey == "" || req.RuleID == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "migration_key and rule_id are required"))
		return
	}
	if err := h.store.DeleteAlertRule(c.Request.Context(), req.MigrationKey, req.RuleID); err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(true))
}

// List 查询指定任务的告警规则列表。
func (h *AlertRuleHandler) List(c *gin.Context) {
	var req struct {
		MigrationKey string `json:"migration_key"`
	}
	_ = c.ShouldBindJSON(&req)
	rules, err := h.store.ListAlertRules(c.Request.Context(), req.MigrationKey)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(rules))
}
