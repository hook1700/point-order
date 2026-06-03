package shop

import "time"

// Shop 商户模型
type Shop struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone"`
	Password  string    `json:"-"` // 不输出到 JSON
	Status    int       `json:"status"` // 1=正常 0=禁用
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// RegisterReq 注册请求
type RegisterReq struct {
	Name     string `json:"name" binding:"required,min=2,max=50"`
	Phone    string `json:"phone" binding:"required,len=11"`
	Password string `json:"password" binding:"required,min=6,max=32"`
}

// LoginReq 登录请求
type LoginReq struct {
	Phone    string `json:"phone" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResp 登录响应
type LoginResp struct {
	Token    string `json:"token"`
	ShopID   int64  `json:"shopId"`
	ShopName string `json:"shopName"`
}
