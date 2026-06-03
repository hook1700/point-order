package product

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"point-order/pkg/logger"
	"point-order/pkg/snowflake"

	"go.uber.org/zap"
)

// StockInitializer 库存初始化接口（由 stock domain 实现）
type StockInitializer interface {
	SetStock(ctx context.Context, shopID int64, skuID int64, quantity int) error
}

// Service 商品业务逻辑
type Service struct {
	repo             *Repository
	rdb              *redis.Client
	stockInitializer StockInitializer
}

// NewService 创建 Service
func NewService(repo *Repository, rdb *redis.Client, stockInit StockInitializer) *Service {
	return &Service{
		repo:             repo,
		rdb:              rdb,
		stockInitializer: stockInit,
	}
}

// Create 创建商品
func (s *Service) Create(ctx context.Context, shopID int64, req *CreateReq) (*Product, error) {
	product := &Product{
		ID:         snowflake.MustGenID(),
		ShopID:     shopID,
		Name:       req.Name,
		Price:      req.Price,
		Stock:      req.Stock,
		CategoryID: req.CategoryID,
		Image:      req.Image,
		Status:     1, // 默认上架
	}

	if err := s.repo.Create(ctx, product); err != nil {
		return nil, err
	}

	// 同步库存到 Redis
	if err := s.stockInitializer.SetStock(ctx, shopID, product.ID, req.Stock); err != nil {
		logger.Error("sync stock to redis failed",
			zap.Int64("shopId", shopID),
			zap.Int64("productId", product.ID),
			zap.Error(err),
		)
	}

	// 清除列表缓存
	s.invalidateListCache(ctx, shopID)

	return product, nil
}

// List 查询商品列表（带缓存）
func (s *Service) List(ctx context.Context, shopID int64, req *ListReq) ([]*Product, int64, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	// 尝试从缓存读取（仅对无过滤条件的第一页）
	if req.CategoryID == 0 && req.Status == nil && req.Page == 1 {
		cacheKey := fmt.Sprintf("shop:%d:products:page1", shopID)
		cached, err := s.rdb.Get(ctx, cacheKey).Bytes()
		if err == nil {
			var result struct {
				List  []*Product `json:"list"`
				Total int64      `json:"total"`
			}
			if json.Unmarshal(cached, &result) == nil {
				return result.List, result.Total, nil
			}
		}
	}

	products, total, err := s.repo.List(ctx, shopID, req)
	if err != nil {
		return nil, 0, err
	}

	// 缓存第一页结果
	if req.CategoryID == 0 && req.Status == nil && req.Page == 1 {
		cacheKey := fmt.Sprintf("shop:%d:products:page1", shopID)
		data, _ := json.Marshal(map[string]interface{}{
			"list":  products,
			"total": total,
		})
		s.rdb.Set(ctx, cacheKey, data, 60*time.Second)
	}

	return products, total, nil
}

// GetByID 查询单个商品
func (s *Service) GetByID(ctx context.Context, shopID, productID int64) (*Product, error) {
	return s.repo.GetByID(ctx, shopID, productID)
}

// Update 更新商品
func (s *Service) Update(ctx context.Context, shopID, productID int64, req *UpdateReq) error {
	if err := s.repo.Update(ctx, shopID, productID, req); err != nil {
		return err
	}

	// 如果更新了库存，同步到 Redis
	if req.Stock != nil {
		if err := s.stockInitializer.SetStock(ctx, shopID, productID, *req.Stock); err != nil {
			logger.Error("sync stock update to redis failed",
				zap.Int64("shopId", shopID),
				zap.Int64("productId", productID),
				zap.Error(err),
			)
		}
	}

	s.invalidateListCache(ctx, shopID)
	return nil
}

// Delete 删除商品
func (s *Service) Delete(ctx context.Context, shopID, productID int64) error {
	if err := s.repo.Delete(ctx, shopID, productID); err != nil {
		return err
	}
	s.invalidateListCache(ctx, shopID)
	return nil
}

func (s *Service) invalidateListCache(ctx context.Context, shopID int64) {
	cacheKey := fmt.Sprintf("shop:%d:products:page1", shopID)
	s.rdb.Del(ctx, cacheKey)
}
