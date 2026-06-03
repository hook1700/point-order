package limiter

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RateLimiter 基于 Redis 滑动窗口的限流器
type RateLimiter struct {
	rdb    *redis.Client
	limit  int           // 窗口内最大请求数
	window time.Duration // 窗口大小
}

// NewRateLimiter 创建限流器
func NewRateLimiter(rdb *redis.Client, limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		rdb:    rdb,
		limit:  limit,
		window: window,
	}
}

// Allow 判断是否允许请求（按 shop_id 隔离）
func (r *RateLimiter) Allow(ctx context.Context, shopID int64) (bool, error) {
	key := fmt.Sprintf("rate_limit:shop:%d", shopID)
	now := time.Now().UnixMicro()
	windowStart := now - r.window.Microseconds()

	pipe := r.rdb.Pipeline()

	// 移除窗口外的记录
	pipe.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", windowStart))

	// 统计窗口内请求数
	countCmd := pipe.ZCard(ctx, key)

	// 添加当前请求
	pipe.ZAdd(ctx, key, redis.Z{Score: float64(now), Member: now})

	// 设置过期时间
	pipe.Expire(ctx, key, r.window+time.Second)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return false, fmt.Errorf("rate limiter exec: %w", err)
	}

	count := countCmd.Val()
	if count >= int64(r.limit) {
		// 超出限制，移除刚加入的记录
		r.rdb.ZRem(ctx, key, now)
		return false, nil
	}

	return true, nil
}
