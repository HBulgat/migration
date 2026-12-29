package service

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/HBulgat/migration-demo-go/model"
	"github.com/HBulgat/migration-demo-go/repository"
)

type OrderV2Service struct {
	repo *repository.SeedStore
}

func NewOrderV2Service(repo *repository.SeedStore) *OrderV2Service {
	return &OrderV2Service{repo: repo}
}

func (s *OrderV2Service) GetOrderDetail(q model.OrderQuery) (*model.OrderDetailResp, error) {
	time.Sleep(time.Duration(5+rand.Intn(10)) * time.Millisecond)

	if strings.Contains(q.UserID, "err") {
		return nil, errors.New("order-service-v2: upstream pricing RPC timeout")
	}

	ord := s.repo.FindOrder(q.OrderID, q.UserID, q.Region)
	// Return items in reversed order to verify SORT rule on $.items by sku_id
	items := make([]model.OrderItem, 0, len(ord.Lines))
	subtotal := 0.0
	for i := len(ord.Lines) - 1; i >= 0; i-- {
		line := ord.Lines[i]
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
	shipping := 0.00
	etaDays := 2
	// Tiny rounding delta (0.004) filtered by TOLERANCE 0.01
	payable := subtotal - discount + 0.004

	// Intentional pricing bug on orders ending with 9 -> real diff
	if ord.OrderID%10 == 9 {
		discount = discount - 15.00
		payable = subtotal - discount
	}
	// Overseas shipping & ETA diff -> real diff
	if ord.Region == "overseas" {
		shipping = 35.00
		payable += shipping
		etaDays = 5
	}

	return &model.OrderDetailResp{
		OrderID: ord.OrderID,
		UserID:  ord.UserID,
		Region:  ord.Region,
		Meta: model.OrderMeta{
			RequestID:  fmt.Sprintf("new-req-%d", time.Now().UnixNano()),
			ServerTime: time.Now().UnixMilli(),
			Source:     "order-service-v2",
		},
		Items: items,
		Pricing: model.OrderPricing{
			Subtotal: subtotal,
			Discount: discount,
			Shipping: shipping,
			Payable:  payable,
		},
		Logistics: model.OrderLogistics{
			Carrier:       "SF-Express",
			TrackingNo:    fmt.Sprintf("SF%d", ord.OrderID%1000000),
			ETADays:       etaDays,
			WarehouseCode: "WH-SH-01",
		},
	}, nil
}
