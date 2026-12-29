package service

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/HBulgat/migration-demo-go/model"
	"github.com/HBulgat/migration-demo-go/repository"
)

type OrderLegacyService struct {
	repo *repository.SeedStore
}

func NewOrderLegacyService(repo *repository.SeedStore) *OrderLegacyService {
	return &OrderLegacyService{repo: repo}
}

func (s *OrderLegacyService) GetOrderDetail(q model.OrderQuery) (*model.OrderDetailResp, error) {
	time.Sleep(time.Duration(15+rand.Intn(20)) * time.Millisecond)

	ord := s.repo.FindOrder(q.OrderID, q.UserID, q.Region)
	items := make([]model.OrderItem, 0, len(ord.Lines))
	subtotal := 0.0
	for _, line := range ord.Lines {
		sku, ok := s.repo.FindSKU(line.SKUID)
		if !ok {
			continue
		}
		items = append(items, model.OrderItem{
			SKUID:    sku.SKUID,
			Title:    sku.Title,
			Quantity: line.Quantity,
			Price:    sku.Price,
		})
		subtotal += sku.Price * float64(line.Quantity)
	}

	discount := s.repo.CouponDiscount(ord.CouponCode)
	payable := subtotal - discount
	if payable < 0 {
		payable = 0
	}

	return &model.OrderDetailResp{
		OrderID: ord.OrderID,
		UserID:  ord.UserID,
		Region:  ord.Region,
		Meta: model.OrderMeta{
			RequestID:  fmt.Sprintf("old-req-%d", time.Now().UnixNano()),
			ServerTime: time.Now().UnixMilli(),
			Source:     "legacy-monolith",
		},
		Items: items,
		Pricing: model.OrderPricing{
			Subtotal: subtotal,
			Discount: discount,
			Shipping: 0.00,
			Payable:  payable,
		},
		Logistics: model.OrderLogistics{
			Carrier:    "SF-Express",
			TrackingNo: fmt.Sprintf("SF%d", ord.OrderID%1000000),
			ETADays:    2,
		},
	}, nil
}
