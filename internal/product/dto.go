package product

// CreateReq 创建商品请求
type CreateReq struct {
	Name       string `json:"name" binding:"required,min=1,max=100"`
	Price      int64  `json:"price" binding:"required,gt=0"`
	Stock      int    `json:"stock" binding:"required,gte=0"`
	CategoryID int64  `json:"categoryId"`
	Image      string `json:"image"`
}

// UpdateReq 更新商品请求
type UpdateReq struct {
	Name       *string `json:"name" binding:"omitempty,min=1,max=100"`
	Price      *int64  `json:"price" binding:"omitempty,gt=0"`
	Stock      *int    `json:"stock" binding:"omitempty,gte=0"`
	CategoryID *int64  `json:"categoryId"`
	Image      *string `json:"image"`
	Status     *int    `json:"status" binding:"omitempty,oneof=0 1"`
}

// ListReq 商品列表请求
type ListReq struct {
	Page       int   `form:"page" binding:"omitempty,gte=1"`
	PageSize   int   `form:"pageSize" binding:"omitempty,gte=1,lte=50"`
	CategoryID int64 `form:"categoryId"`
	Status     *int  `form:"status"`
}

// ProductResp 商品响应
type ProductResp struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Price      int64  `json:"price"`
	Stock      int    `json:"stock"`
	CategoryID int64  `json:"categoryId"`
	Image      string `json:"image"`
	Status     int    `json:"status"`
}
