package repository

import "github.com/HBulgat/migration-demo-go/model"

// SeedStore holds pre-populated users, SKUs, coupons, and orders so the demo works out of the box.
type SeedStore struct {
	users   map[string]model.User
	skus    map[int64]model.SKU
	coupons map[string]float64
	orders  map[int64]model.OrderRecord
}

func NewSeedStore() *SeedStore {
	return &SeedStore{
		users: map[string]model.User{
			"u_vip_1":   {UserID: "u_vip_1", Nickname: "Alice (VIP)", Region: "cn", Level: 5, VIP: true, Tags: []string{"vip", "verified"}},
			"u_vip_2":   {UserID: "u_vip_2", Nickname: "Bob (VIP)", Region: "cn", Level: 4, VIP: true, Tags: []string{"vip", "early_adopter"}},
			"u_blocked": {UserID: "u_blocked", Nickname: "Blocked User", Region: "cn", Level: 1, VIP: false, Tags: []string{"risk"}},
			"u_err_1":   {UserID: "u_err_1", Nickname: "Chaos User", Region: "cn", Level: 3, VIP: true, Tags: []string{"chaos"}},
			"u_us_1":    {UserID: "u_us_1", Nickname: "Charlie (US)", Region: "us", Level: 3, VIP: false, Tags: []string{"overseas"}},
		},
		skus: map[int64]model.SKU{
			1001: {SKUID: 1001, Title: "机械键盘 Pro", Category: "peripheral", Price: 599.00, Stock: 120},
			1002: {SKUID: 1002, Title: "静音鼠标 Air", Category: "peripheral", Price: 149.50, Stock: 300},
			1003: {SKUID: 1003, Title: "USB-C 扩展坞", Category: "accessory", Price: 199.00, Stock: 85},
			1004: {SKUID: 1004, Title: "4K 显示器 27寸", Category: "display", Price: 2499.00, Stock: 40},
		},
		coupons: map[string]float64{
			"VIP97":  97.00,
			"NEW50":  50.00,
			"NONE":   0.00,
		},
		orders: map[int64]model.OrderRecord{
			9007199254740991: {
				OrderID:    9007199254740991,
				UserID:     "u_vip_1",
				Region:     "cn",
				CouponCode: "VIP97",
				Lines:      []model.OrderLine{{SKUID: 1001, Quantity: 1}, {SKUID: 1002, Quantity: 2}, {SKUID: 1003, Quantity: 1}},
			},
			9007199254740019: {
				OrderID:    9007199254740019,
				UserID:     "u_vip_2",
				Region:     "cn",
				CouponCode: "VIP97",
				Lines:      []model.OrderLine{{SKUID: 1001, Quantity: 1}, {SKUID: 1004, Quantity: 1}},
			},
		},
	}
}

func (s *SeedStore) FindUser(userID, fallbackRegion string) model.User {
	if u, ok := s.users[userID]; ok {
		if fallbackRegion != "" {
			u.Region = fallbackRegion
		}
		return u
	}
	return model.User{
		UserID:   userID,
		Nickname: "user_" + userID,
		Region:   fallbackRegion,
		Level:    3,
		Tags:     []string{"active", "verified"},
	}
}

func (s *SeedStore) FindOrder(orderID int64, userID, region string) model.OrderRecord {
	if ord, ok := s.orders[orderID]; ok {
		if userID != "" {
			ord.UserID = userID
		}
		if region != "" {
			ord.Region = region
		}
		return ord
	}
	return model.OrderRecord{
		OrderID:    orderID,
		UserID:     userID,
		Region:     region,
		CouponCode: "VIP97",
		Lines: []model.OrderLine{
			{SKUID: 1001, Quantity: 1},
			{SKUID: 1002, Quantity: 2},
			{SKUID: 1003, Quantity: 1},
		},
	}
}

func (s *SeedStore) FindSKU(skuID int64) (model.SKU, bool) {
	sku, ok := s.skus[skuID]
	return sku, ok
}

func (s *SeedStore) CouponDiscount(code string) float64 {
	return s.coupons[code]
}
