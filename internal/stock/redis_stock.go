package stock

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/redis/go-redis/v9"

	"point-order/pkg/logger"

	"go.uber.org/zap"
)

//go:embed lua/decr_stock.lua
var decrStockScript string

// StockItem 扣减库存项
type StockItem struct {
	SkuID    int64
	Quantity int
}

// RedisStock Redis 库存操作
type RedisStock struct {
	rdb        *redis.Client
	decrScript *redis.Script
}

// NewRedisStock 创建 Redis 库存操作实例
func NewRedisStock(rdb *redis.Client) *RedisStock {
	return &RedisStock{
		rdb:        rdb,
		decrScript: redis.NewScript(decrStockScript),
	}
}

// stockKey 生成库存 Key
func stockKey(shopID, skuID int64) string {
	return fmt.Sprintf("shop:%d:stock:%d", shopID, skuID)
}

// DecrStock 批量原子扣减库存
func (s *RedisStock) DecrStock(ctx context.Context, shopID int64, items []StockItem) error {
	if len(items) == 0 {
		return nil
	}

	keys := make([]string, len(items))
	args := make([]interface{}, len(items))
	for i, item := range items {
		keys[i] = stockKey(shopID, item.SkuID)
		args[i] = item.Quantity
	}

	result, err := s.decrScript.Run(ctx, s.rdb, keys, args...).Int64Slice()
	if err != nil {
		return fmt.Errorf("exec decr stock lua: %w", err)
	}

	if len(result) < 2 {
		return fmt.Errorf("unexpected lua result")
	}

	status := result[0]
	switch status {
	case 1:
		return nil // 扣减成功
	case -1:
		idx := result[1]
		return fmt.Errorf("stock insufficient for sku %d", items[idx-1].SkuID)
	case -2:
		idx := result[1]
		return fmt.Errorf("stock key not found for sku %d", items[idx-1].SkuID)
	default:
		return fmt.Errorf("unknown lua status: %d", status)
	}
}

// IncrStock 回补库存（订单创建失败时调用）
func (s *RedisStock) IncrStock(ctx context.Context, shopID int64, items []StockItem) {
	for _, item := range items {
		key := stockKey(shopID, item.SkuID)
		if err := s.rdb.IncrBy(ctx, key, int64(item.Quantity)).Err(); err != nil {
			logger.Error("incr stock failed",
				zap.Int64("shopId", shopID),
				zap.Int64("skuId", item.SkuID),
				zap.Int("quantity", item.Quantity),
				zap.Error(err),
			)
		}
	}
}

// SetStock 设置库存（商品上架/修改库存时调用）
func (s *RedisStock) SetStock(ctx context.Context, shopID, skuID int64, quantity int) error {
	key := stockKey(shopID, skuID)
	return s.rdb.Set(ctx, key, quantity, 0).Err()
}

// GetStock 查询库存
func (s *RedisStock) GetStock(ctx context.Context, shopID, skuID int64) (int, error) {
	key := stockKey(shopID, skuID)
	val, err := s.rdb.Get(ctx, key).Int()
	if err != nil {
		if err == redis.Nil {
			return 0, fmt.Errorf("stock not found for sku %d", skuID)
		}
		return 0, err
	}
	return val, nil
}
