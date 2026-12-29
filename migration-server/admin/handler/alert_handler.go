package handler

import (
	"net/http"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/HBulgat/migration-server/utils"
	"github.com/gin-gonic/gin"
)

// alertHandler 处理告警规则与告警消息模板的增删改查。
type AlertHandler struct {
	store configstore.Store
}

func NewAlertHandler(store configstore.Store) *AlertHandler {
	return &AlertHandler{store: store}
}

// CreateAlertRule 创建告警规则。
func (h *AlertHandler) CreateAlertRule(c *gin.Context) {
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

// UpdateAlertRule 更新告警规则配置。
func (h *AlertHandler) UpdateAlertRule(c *gin.Context) {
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

// UpdateAlertRuleEnable 切换告警规则的启用状态。
func (h *AlertHandler) UpdateAlertRuleEnable(c *gin.Context) {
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

// DeleteAlertRule 删除指定的告警规则。
func (h *AlertHandler) DeleteAlertRule(c *gin.Context) {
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

// ListAlertRules 查询指定任务的告警规则列表。
func (h *AlertHandler) ListAlertRules(c *gin.Context) {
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

// CreateAlertTemplate 创建告警消息模板。
func (h *AlertHandler) CreateAlertTemplate(c *gin.Context) {
	var req model.AlertTemplate
	if err := c.ShouldBindJSON(&req); err != nil || req.TemplateKey == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "template_key is required"))
		return
	}
	if err := h.store.CreateAlertTemplate(c.Request.Context(), &req); err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(&req))
}

// UpdateAlertTemplate 更新告警消息模板内容。
func (h *AlertHandler) UpdateAlertTemplate(c *gin.Context) {
	var req model.AlertTemplate
	if err := c.ShouldBindJSON(&req); err != nil || req.TemplateKey == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, "template_key is required"))
		return
	}
	if err := h.store.UpdateAlertTemplate(c.Request.Context(), &req); err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(&req))
}

// ListAlertTemplates 返回全部告警消息模板列表。
func (h *AlertHandler) ListAlertTemplates(c *gin.Context) {
	tpls, err := h.store.ListAlertTemplates(c.Request.Context())
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(tpls))
}
