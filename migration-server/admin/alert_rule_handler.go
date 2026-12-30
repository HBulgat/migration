package admin

import (
	"net/http"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/service"
	"github.com/gin-gonic/gin"
)

// AlertRuleHandler 处理告警规则的增删改查与启停控制。
type AlertRuleHandler struct {
	svc *service.AlertService
}

// NewAlertRuleHandler 创建告警规则处理器。
func NewAlertRuleHandler(svc *service.AlertService) *AlertRuleHandler {
	return &AlertRuleHandler{svc: svc}
}

// Create 创建告警规则。
func (h *AlertRuleHandler) Create(c *gin.Context) {
	var req model.AlertRule
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	rule, err := h.svc.CreateAlertRule(c.Request.Context(), &req)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(rule))
}

// Update 更新告警规则配置。
func (h *AlertRuleHandler) Update(c *gin.Context) {
	var req model.AlertRule
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	rule, err := h.svc.UpdateAlertRule(c.Request.Context(), &req)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(rule))
}

// UpdateEnable 切换告警规则的启用状态。
func (h *AlertRuleHandler) UpdateEnable(c *gin.Context) {
	var req struct {
		MigrationKey string `json:"migration_key"`
		RuleID       string `json:"rule_id"`
		Enable       bool   `json:"enable"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	rule, err := h.svc.UpdateAlertRuleEnable(c.Request.Context(), req.MigrationKey, req.RuleID, req.Enable)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(rule))
}

// Delete 删除指定的告警规则。
func (h *AlertRuleHandler) Delete(c *gin.Context) {
	var req struct {
		MigrationKey string `json:"migration_key"`
		RuleID       string `json:"rule_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	if err := h.svc.DeleteAlertRule(c.Request.Context(), req.MigrationKey, req.RuleID); err != nil {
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
	rules, err := h.svc.ListAlertRules(c.Request.Context(), req.MigrationKey)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(rules))
}
