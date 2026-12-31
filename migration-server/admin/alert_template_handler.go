package admin

import (
	"net/http"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/service"
	"github.com/gin-gonic/gin"
)

// AlertTemplateHandler 处理告警消息模板的增删改查。
type AlertTemplateHandler struct {
	svc *service.AlertService
}

// NewAlertTemplateHandler 创建告警消息模板处理器。
func NewAlertTemplateHandler(svc *service.AlertService) *AlertTemplateHandler {
	return &AlertTemplateHandler{svc: svc}
}

// Create 创建告警消息模板。
// @Summary      创建告警模板
// @Tags         alert_template
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      model.AlertTemplate  true  "告警模板配置"
// @Success      200   {object}  model.Result[model.AlertTemplate]
// @Router       /api/v1/alert-templates/create [post]
func (h *AlertTemplateHandler) Create(c *gin.Context) {
	var req model.AlertTemplate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	tpl, err := h.svc.CreateAlertTemplate(c.Request.Context(), &req)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(tpl))
}

// Update 更新告警消息模板内容。
// @Summary      更新告警模板
// @Tags         alert_template
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      model.AlertTemplate  true  "告警模板配置"
// @Success      200   {object}  model.Result[model.AlertTemplate]
// @Router       /api/v1/alert-templates/update [post]
func (h *AlertTemplateHandler) Update(c *gin.Context) {
	var req model.AlertTemplate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	tpl, err := h.svc.UpdateAlertTemplate(c.Request.Context(), &req)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(tpl))
}

// List 返回全部告警消息模板列表。
// @Summary      查询告警模板列表
// @Tags         alert_template
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  model.Result[[]model.AlertTemplate]
// @Router       /api/v1/alert-templates/list [post]
func (h *AlertTemplateHandler) List(c *gin.Context) {
	tpls, err := h.svc.ListAlertTemplates(c.Request.Context())
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(tpls))
}
