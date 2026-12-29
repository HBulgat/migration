package model

type User struct {
	UserID   string   `json:"user_id"`
	Nickname string   `json:"nickname"`
	Region   string   `json:"region"`
	Level    int      `json:"level"`
	VIP      bool     `json:"vip"`
	Tags     []string `json:"tags"`
}

type SKU struct {
	SKUID    int64   `json:"sku_id"`
	Title    string  `json:"title"`
	Category string  `json:"category"`
	Price    float64 `json:"price"`
	Stock    int     `json:"stock"`
}

type OrderLine struct {
	SKUID    int64 `json:"sku_id"`
	Quantity int   `json:"quantity"`
}

type OrderRecord struct {
	OrderID    int64       `json:"order_id"`
	UserID     string      `json:"user_id"`
	Region     string      `json:"region"`
	CouponCode string      `json:"coupon_code"`
	Lines      []OrderLine `json:"lines"`
}

type OrderMeta struct {
	RequestID  string `json:"request_id"`
	ServerTime int64  `json:"server_time"`
	Source     string `json:"source"`
}

type OrderItem struct {
	SKUID    int64   `json:"sku_id"`
	Title    string  `json:"title"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
}

type OrderPricing struct {
	Subtotal float64 `json:"subtotal"`
	Discount float64 `json:"discount"`
	Shipping float64 `json:"shipping"`
	Payable  float64 `json:"payable"`
}

type OrderLogistics struct {
	Carrier       string `json:"carrier"`
	TrackingNo    string `json:"tracking_no"`
	ETADays       int    `json:"eta_days"`
	WarehouseCode string `json:"warehouse_code,omitempty"`
}

type OrderDetailResp struct {
	OrderID   int64          `json:"order_id"`
	UserID    string         `json:"user_id"`
	Region    string         `json:"region"`
	Meta      OrderMeta      `json:"meta"`
	Items     []OrderItem    `json:"items"`
	Pricing   OrderPricing   `json:"pricing"`
	Logistics OrderLogistics `json:"logistics"`
}

type OrderQuery struct {
	TraceID string
	OrderID int64
	UserID  string
	Region  string
	VIP     bool
}

type ProfileQuery struct {
	TraceID string
	UserID  string
	Region  string
}

type UserProfileResp struct {
	UserID    string   `json:"user_id"`
	Nickname  string   `json:"nickname"`
	Region    string   `json:"region"`
	Level     int      `json:"level"`
	Tags      []string `json:"tags"`
	Timestamp int64    `json:"timestamp"`
}
