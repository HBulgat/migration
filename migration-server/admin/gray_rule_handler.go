package admin

import (
	"net/http"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/service"
	"github.com/gin-gonic/gin"
)

// GrayRuleHandler 处理灰度规则的增删改查与启停控制。
type GrayRuleHandler struct {
	svc *service.RuleService
}

// NewGrayRuleHandler 创建灰度规则处理器。
func NewGrayRuleHandler(svc *service.RuleService) *GrayRuleHandler {
	return &GrayRuleHandler{svc: svc}
}

// Create 创建灰度规则。
// @Summary      创建灰度规则
// @Tags         gray_rule
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      model.GrayRule  true  "灰度规则配置"
// @Success      200   {object}  model.Result[model.GrayRule]
// @Router       /api/v1/gray_rule/create [post]
func (h *GrayRuleHandler) Create(c *gin.Context) {
	var req model.GrayRule
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	rule, err := h.svc.CreateGrayRule(c.Request.Context(), &req)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(rule))
}

// Update 更新灰度规则内容。
// @Summary      更新灰度规则
// @Tags         gray_rule
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      model.GrayRule  true  "灰度规则配置"
// @Success      200   {object}  model.Result[model.GrayRule]
// @Router       /api/v1/gray_rule/update [post]
func (h *GrayRuleHandler) Update(c *gin.Context) {
	var req model.GrayRule
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	rule, err := h.svc.UpdateGrayRule(c.Request.Context(), &req)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(rule))
}

// UpdateEnable 切换指定灰度规则的启用状态。
// @Summary      启停灰度规则
// @Tags         gray_rule
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      RuleEnableRequest  true  "启停参数"
// @Success      200   {object}  model.Result[model.GrayRule]
// @Router       /api/v1/gray_rule/update_enable [post]
func (h *GrayRuleHandler) UpdateEnable(c *gin.Context) {
	var req RuleEnableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	rule, err := h.svc.UpdateGrayRuleEnable(c.Request.Context(), req.MigrationKey, req.RuleID, req.Enable)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(rule))
}

// Delete 删除指定的灰度规则。
// @Summary      删除灰度规则
// @Tags         gray_rule
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      RuleDeleteRequest  true  "删除参数"
// @Success      200   {object}  model.Result[bool]
// @Router       /api/v1/gray_rule/delete [post]
func (h *GrayRuleHandler) Delete(c *gin.Context) {
	var req RuleDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	if err := h.svc.DeleteGrayRule(c.Request.Context(), req.MigrationKey, req.RuleID); err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(true))
}

// List 查询指定任务的灰度规则列表。
// @Summary      查询灰度规则列表
// @Tags         gray_rule
// @Produce      json
// @Security     BearerAuth
// @Param        migration_key  query     string  true  "迁移任务标识"
// @Success      200            {object}  model.Result[[]model.GrayRule]
// @Router       /api/v1/gray_rule/list [get]
func (h *GrayRuleHandler) List(c *gin.Context) {
	rules, err := h.svc.ListGrayRules(c.Request.Context(), c.Query("migration_key"))
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(rules))
}
