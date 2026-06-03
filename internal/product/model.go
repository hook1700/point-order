package product

import "time"

// Product 商品模型
type Product struct {
	ID         int64     `json:"id"`
	ShopID     int64     `json:"shopId"`
	Name       string    `json:"name"`
	Price      int64     `json:"price"` // 单位：分
	Stock      int       `json:"stock"`
	CategoryID int64     `json:"categoryId"`
	Image      string    `json:"image"`
	Status     int       `json:"status"` // 1=上架 0=下架
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}
