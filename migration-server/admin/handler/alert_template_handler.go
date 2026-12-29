package handler

import (
	"net/http"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/gin-gonic/gin"
)

// AlertTemplateHandler 处理告警消息模板的增删改查。
type AlertTemplateHandler struct {
	store configstore.Store
}

// NewAlertTemplateHandler 创建告警消息模板处理器。
func NewAlertTemplateHandler(store configstore.Store) *AlertTemplateHandler {
	return &AlertTemplateHandler{store: store}
}

// Create 创建告警消息模板。
func (h *AlertTemplateHandler) Create(c *gin.Context) {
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

// Update 更新告警消息模板内容。
func (h *AlertTemplateHandler) Update(c *gin.Context) {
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

// List 返回全部告警消息模板列表。
func (h *AlertTemplateHandler) List(c *gin.Context) {
	tpls, err := h.store.ListAlertTemplates(c.Request.Context())
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(tpls))
}
