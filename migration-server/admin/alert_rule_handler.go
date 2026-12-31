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
// @Summary      创建告警规则
// @Tags         alert_rule
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      model.AlertRule  true  "告警规则配置"
// @Success      200   {object}  model.Result[model.AlertRule]
// @Router       /api/v1/alert-rules/create [post]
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
// @Summary      更新告警规则
// @Tags         alert_rule
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      model.AlertRule  true  "告警规则配置"
// @Success      200   {object}  model.Result[model.AlertRule]
// @Router       /api/v1/alert-rules/update [post]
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
// @Summary      启停告警规则
// @Tags         alert_rule
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      RuleEnableRequest  true  "启停参数"
// @Success      200   {object}  model.Result[model.AlertRule]
// @Router       /api/v1/alert-rules/update-enable [post]
func (h *AlertRuleHandler) UpdateEnable(c *gin.Context) {
	var req RuleEnableRequest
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
// @Summary      删除告警规则
// @Tags         alert_rule
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      RuleDeleteRequest  true  "删除参数"
// @Success      200   {object}  model.Result[bool]
// @Router       /api/v1/alert-rules/delete [post]
func (h *AlertRuleHandler) Delete(c *gin.Context) {
	var req RuleDeleteRequest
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
// @Summary      查询告警规则列表
// @Tags         alert_rule
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      AlertRuleListRequest  false  "查询条件"
// @Success      200   {object}  model.Result[[]model.AlertRule]
// @Router       /api/v1/alert-rules/list [post]
func (h *AlertRuleHandler) List(c *gin.Context) {
	var req AlertRuleListRequest
	_ = c.ShouldBindJSON(&req)
	rules, err := h.svc.ListAlertRules(c.Request.Context(), req.MigrationKey)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(rules))
}
