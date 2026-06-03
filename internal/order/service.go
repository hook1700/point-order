package order

import (
	"context"
	"fmt"
	"time"

	"point-order/internal/common/limiter"
	"point-order/internal/product"
	"point-order/internal/stock"
	"point-order/pkg/errcode"
	"point-order/pkg/logger"
	"point-order/pkg/snowflake"

	"go.uber.org/zap"
)

// PrintProducer 打印任务生产者接口（由 print domain 实现）
type PrintProducer interface {
	PushPrintTask(ctx context.Context, shopID int64, orderID int64, orderNo string, items []*OrderItem) error
}

// Service 订单业务逻辑
type Service struct {
	repo         *Repository
	stockSvc     stock.Service
	productRepo  *product.Repository
	printProducer PrintProducer
	limiter      *limiter.RateLimiter
}

// NewService 创建订单 Service
func NewService(
	repo *Repository,
	stockSvc stock.Service,
	productRepo *product.Repository,
	printProducer PrintProducer,
	lim *limiter.RateLimiter,
) *Service {
	return &Service{
		repo:          repo,
		stockSvc:      stockSvc,
		productRepo:   productRepo,
		printProducer: printProducer,
		limiter:       lim,
	}
}

// CreateOrder 创建订单（核心链路）
func (s *Service) CreateOrder(ctx context.Context, shopID int64, req *CreateReq) (*CreateResp, int) {
	// 1. 参数校验
	if err := req.Validate(); err != nil {
		return nil, errcode.ErrParam
	}

	// 2. 限流检查
	allowed, err := s.limiter.Allow(ctx, shopID)
	if err != nil {
		logger.Error("rate limiter error", zap.Error(err), zap.Int64("shopId", shopID))
		return nil, errcode.ErrInternal
	}
	if !allowed {
		return nil, errcode.ErrRateLimit
	}

	// 3. 查询商品信息（获取价格快照）
	stockItems := make([]stock.StockItem, 0, len(req.Items))
	orderItems := make([]*OrderItem, 0, len(req.Items))
	var totalAmount int64

	for _, item := range req.Items {
		p, err := s.productRepo.GetByID(ctx, shopID, item.ProductID)
		if err != nil {
			logger.Error("query product failed", zap.Error(err))
			return nil, errcode.ErrInternal
		}
		if p == nil || p.Status != 1 {
			return nil, errcode.ErrProductNotFound
		}

		amount := p.Price * int64(item.Quantity)
		totalAmount += amount

		stockItems = append(stockItems, stock.StockItem{
			SkuID:    item.ProductID,
			Quantity: item.Quantity,
		})

		orderItems = append(orderItems, &OrderItem{
			ID:        snowflake.MustGenID(),
			ShopID:    shopID,
			ProductID: item.ProductID,
			Name:      p.Name,
			Price:     p.Price,
			Quantity:  item.Quantity,
			Amount:    amount,
		})
	}

	// 4. Redis Lua 原子扣库存
	if err := s.stockSvc.DecrStock(ctx, shopID, stockItems); err != nil {
		logger.Warn("stock insufficient",
			zap.Int64("shopId", shopID),
			zap.Error(err),
		)
		return nil, errcode.ErrStockInsufficient
	}

	// 5. MySQL 创建订单（失败则回补库存）
	orderID := snowflake.MustGenID()
	orderNo := generateOrderNo(shopID)

	order := &Order{
		ID:          orderID,
		ShopID:      shopID,
		OrderNo:     orderNo,
		Status:      StatusPending,
		TotalAmount: totalAmount,
		ItemCount:   len(orderItems),
		Remark:      req.Remark,
	}

	for _, item := range orderItems {
		item.OrderID = orderID
	}

	if err := s.repo.CreateOrder(ctx, order, orderItems); err != nil {
		logger.Error("create order in mysql failed",
			zap.Int64("shopId", shopID),
			zap.String("orderNo", orderNo),
			zap.Error(err),
		)
		// 回补库存
		s.stockSvc.IncrStock(ctx, shopID, stockItems)
		return nil, errcode.ErrOrderCreate
	}

	// 6. 异步推送打印任务（不阻塞主流程）
	go func() {
		bgCtx := context.Background()
		if err := s.printProducer.PushPrintTask(bgCtx, shopID, orderID, orderNo, orderItems); err != nil {
			logger.Error("push print task failed",
				zap.Int64("shopId", shopID),
				zap.Int64("orderId", orderID),
				zap.Error(err),
			)
		}
	}()

	return &CreateResp{
		OrderID:     orderID,
		OrderNo:     orderNo,
		TotalAmount: totalAmount,
	}, errcode.Success
}

// GetOrder 查询订单详情
func (s *Service) GetOrder(ctx context.Context, shopID, orderID int64) (*OrderDetailResp, int) {
	order, err := s.repo.GetByID(ctx, shopID, orderID)
	if err != nil {
		logger.Error("get order failed", zap.Error(err))
		return nil, errcode.ErrInternal
	}
	if order == nil {
		return nil, errcode.ErrOrderNotFound
	}

	items, err := s.repo.GetItems(ctx, shopID, orderID)
	if err != nil {
		logger.Error("get order items failed", zap.Error(err))
		return nil, errcode.ErrInternal
	}

	return &OrderDetailResp{
		Order: order,
		Items: items,
	}, errcode.Success
}

// generateOrderNo 生成订单号
func generateOrderNo(shopID int64) string {
	return fmt.Sprintf("%d%d", time.Now().UTC().UnixMilli(), shopID%1000)
}
