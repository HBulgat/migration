package admin

import (
	"net/http"
	"time"

	"github.com/HBulgat/migration-server/model"
	"github.com/HBulgat/migration-server/service"
	"github.com/gin-gonic/gin"
)

// SDKTokenHandler 处理线上服务 SDK 凭证的生成、查看、启停与吊销。
type SDKTokenHandler struct {
	svc *service.SDKTokenService
}

// NewSDKTokenHandler 创建 SDK 凭证管理处理器。
func NewSDKTokenHandler(svc *service.SDKTokenService) *SDKTokenHandler {
	return &SDKTokenHandler{svc: svc}
}

// Create 生成一个新的线上服务 SDK 凭证并一次性返回明文令牌。
func (h *SDKTokenHandler) Create(c *gin.Context) {
	var req struct {
		Name        string     `json:"name"`
		Description string     `json:"description"`
		ExpiresAt   *time.Time `json:"expires_at"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	res, err := h.svc.Create(c.Request.Context(), req.Name, req.Description, req.ExpiresAt)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(res))
}

// List 返回全部 SDK 凭证元信息列表（仅返回脱敏前缀，不暴露明文）。
func (h *SDKTokenHandler) List(c *gin.Context) {
	list, err := h.svc.List(c.Request.Context())
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(list))
}

// UpdateEnable 启用或停用指定的 SDK 凭证。
func (h *SDKTokenHandler) UpdateEnable(c *gin.Context) {
	var req struct {
		TokenID string `json:"token_id"`
		Enable  bool   `json:"enable"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	tok, err := h.svc.UpdateEnable(c.Request.Context(), req.TokenID, req.Enable)
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(tok))
}

// Delete 永久删除指定的 SDK 凭证。
func (h *SDKTokenHandler) Delete(c *gin.Context) {
	var req struct {
		TokenID string `json:"token_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeBadRequest, err.Error()))
		return
	}
	if err := h.svc.Delete(c.Request.Context(), req.TokenID); err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(true))
}
