package order

import "time"

// Order 订单模型
type Order struct {
	ID          int64     `json:"id"`
	ShopID      int64     `json:"shopId"`
	OrderNo     string    `json:"orderNo"`
	Status      int       `json:"status"` // 1=待制作 2=制作中 3=已完成 4=已取消
	TotalAmount int64     `json:"totalAmount"` // 单位：分
	ItemCount   int       `json:"itemCount"`
	Remark      string    `json:"remark"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// OrderItem 订单明细
type OrderItem struct {
	ID        int64  `json:"id"`
	OrderID   int64  `json:"orderId"`
	ShopID    int64  `json:"shopId"`
	ProductID int64  `json:"productId"`
	Name      string `json:"name"`
	Price     int64  `json:"price"` // 下单时单价（快照）
	Quantity  int    `json:"quantity"`
	Amount    int64  `json:"amount"` // price * quantity
}

// OrderStatus 订单状态常量
const (
	StatusPending    = 1 // 待制作
	StatusProcessing = 2 // 制作中
	StatusCompleted  = 3 // 已完成
	StatusCancelled  = 4 // 已取消
)
