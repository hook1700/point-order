package print

import (
	"context"
	"time"

	"point-order/internal/common/mq"
	"point-order/internal/order"
	"point-order/pkg/logger"
	"point-order/pkg/snowflake"

	"go.uber.org/zap"
)

// Producer 打印任务生产者
type Producer struct {
	stream *mq.Stream
}

// NewProducer 创建 Producer
func NewProducer(stream *mq.Stream) *Producer {
	return &Producer{stream: stream}
}

// PushPrintTask 推送打印任务到 Redis Stream
func (p *Producer) PushPrintTask(ctx context.Context, shopID, orderID int64, orderNo string, items []*order.OrderItem) error {
	printItems := make([]PrintItem, 0, len(items))
	for _, item := range items {
		printItems = append(printItems, PrintItem{
			Name:     item.Name,
			Price:    item.Price,
			Quantity: item.Quantity,
			Amount:   item.Amount,
		})
	}

	task := &Task{
		ID:       snowflake.MustGenID(),
		ShopID:   shopID,
		OrderID:  orderID,
		OrderNo:  orderNo,
		Items:    printItems,
		Status:   TaskStatusPending,
		Retry:    0,
		CreateAt: time.Now().UTC(),
	}

	if err := p.stream.Publish(ctx, StreamName, task); err != nil {
		logger.Error("publish print task failed",
			zap.Int64("shopId", shopID),
			zap.Int64("orderId", orderID),
			zap.Error(err),
		)
		return err
	}

	logger.Info("print task pushed",
		zap.Int64("shopId", shopID),
		zap.Int64("orderId", orderID),
		zap.String("orderNo", orderNo),
	)
	return nil
}

// 确保 Producer 实现了 order.PrintProducer 接口
var _ order.PrintProducer = (*Producer)(nil)
