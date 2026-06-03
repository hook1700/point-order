package order

// CreateReq 创建订单请求
type CreateReq struct {
	Items  []CreateOrderItem `json:"items" binding:"required,min=1"`
	Remark string            `json:"remark" binding:"max=200"`
}

// CreateOrderItem 订单商品项
type CreateOrderItem struct {
	ProductID int64 `json:"productId" binding:"required"`
	Quantity  int   `json:"quantity" binding:"required,gte=1,lte=99"`
}

// CreateResp 创建订单响应
type CreateResp struct {
	OrderID     int64  `json:"orderId"`
	OrderNo     string `json:"orderNo"`
	TotalAmount int64  `json:"totalAmount"`
}

// OrderDetailResp 订单详情响应
type OrderDetailResp struct {
	Order *Order       `json:"order"`
	Items []*OrderItem `json:"items"`
}
