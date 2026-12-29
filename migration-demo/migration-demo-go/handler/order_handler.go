package handler

import (
	"net/http"
	"strconv"

	"github.com/HBulgat/migration-demo-go/model"
	"github.com/HBulgat/migration-demo-go/service"
	migration "github.com/HBulgat/migration-sdk-go"
	"github.com/gin-gonic/gin"
)

type DemoHandler struct {
	orderFn   func(model.OrderQuery) (*model.OrderDetailResp, error)
	profileFn func(model.ProfileQuery) (*model.UserProfileResp, error)
}

func NewDemoHandler(
	client *migration.Client,
	legacyOrder *service.OrderLegacyService,
	v2Order *service.OrderV2Service,
	profileSvc *service.ProfileService,
) *DemoHandler {
	orderFn := migration.WrapTyped[model.OrderQuery, *model.OrderDetailResp](
		client,
		"order-detail-query",
		func(q model.OrderQuery) map[string]any {
			return map[string]any{"trace_id": q.TraceID, "userId": q.UserID, "region": q.Region, "vip": q.VIP}
		},
		nil,
		legacyOrder.GetOrderDetail,
		v2Order.GetOrderDetail,
		nil,
	)

	profileFn := migration.WrapTyped[model.ProfileQuery, *model.UserProfileResp](
		client,
		"user-profile-query",
		func(q model.ProfileQuery) map[string]any {
			return map[string]any{"trace_id": q.TraceID, "userId": q.UserID, "region": q.Region}
		},
		nil,
		profileSvc.GetOldProfile,
		profileSvc.GetNewProfile,
		nil,
	)

	return &DemoHandler{orderFn: orderFn, profileFn: profileFn}
}

func (h *DemoHandler) GetOrderDetail(c *gin.Context) {
	orderID, _ := strconv.ParseInt(c.DefaultQuery("order_id", "9007199254740991"), 10, 64)
	q := model.OrderQuery{
		TraceID: c.GetString("trace_id"),
		OrderID: orderID,
		UserID:  c.DefaultQuery("user_id", "u_vip_1"),
		Region:  c.DefaultQuery("region", "cn"),
		VIP:     c.Query("vip") == "true",
	}
	res, err := h.orderFn(q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "OK", "data": res})
}

func (h *DemoHandler) GetUserProfile(c *gin.Context) {
	q := model.ProfileQuery{
		TraceID: c.GetString("trace_id"),
		UserID:  c.DefaultQuery("user_id", "u_vip_1"),
		Region:  c.DefaultQuery("region", "cn"),
	}
	res, err := h.profileFn(q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "OK", "data": res})
}
