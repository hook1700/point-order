package stock

import "context"

// Service 库存服务（对外暴露的接口）
type Service interface {
	DecrStock(ctx context.Context, shopID int64, items []StockItem) error
	IncrStock(ctx context.Context, shopID int64, items []StockItem)
	SetStock(ctx context.Context, shopID int64, skuID int64, quantity int) error
	GetStock(ctx context.Context, shopID int64, skuID int64) (int, error)
}

// 确保 RedisStock 实现了 Service 接口
var _ Service = (*RedisStock)(nil)
