package admin

import (
	"net/http"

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
// @Summary      签发线上服务 SDK 凭证
// @Description  为线上业务服务生成专用 SDK 接入凭证，仅在创建时一次性返回明文令牌
// @Tags         sdk_token
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      CreateSDKTokenRequest  true  "凭证签发参数"
// @Success      200   {object}  model.Result[model.SDKTokenCreateResult]
// @Router       /api/v1/sdk_token/create [post]
func (h *SDKTokenHandler) Create(c *gin.Context) {
	var req CreateSDKTokenRequest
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
// @Summary      查询 SDK 凭证列表
// @Tags         sdk_token
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  model.Result[[]model.SDKToken]
// @Router       /api/v1/sdk_token/list [get]
func (h *SDKTokenHandler) List(c *gin.Context) {
	list, err := h.svc.List(c.Request.Context())
	if err != nil {
		writeStoreErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.OK(list))
}

// UpdateEnable 启用或停用指定的 SDK 凭证。
// @Summary      启停 SDK 凭证
// @Tags         sdk_token
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      SDKTokenEnableRequest  true  "启停参数"
// @Success      200   {object}  model.Result[model.SDKToken]
// @Router       /api/v1/sdk_token/update_enable [post]
func (h *SDKTokenHandler) UpdateEnable(c *gin.Context) {
	var req SDKTokenEnableRequest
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
// @Summary      吊销删除 SDK 凭证
// @Tags         sdk_token
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      SDKTokenDeleteRequest  true  "删除参数"
// @Success      200   {object}  model.Result[bool]
// @Router       /api/v1/sdk_token/delete [post]
func (h *SDKTokenHandler) Delete(c *gin.Context) {
	var req SDKTokenDeleteRequest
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
