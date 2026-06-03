package print

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"point-order/internal/common/mq"
	"point-order/pkg/logger"

	"go.uber.org/zap"
)

// Consumer 打印任务消费者
type Consumer struct {
	stream  *mq.Stream
	printer Printer
}

// NewConsumer 创建 Consumer
func NewConsumer(stream *mq.Stream, printer Printer) *Consumer {
	return &Consumer{
		stream:  stream,
		printer: printer,
	}
}

// Start 启动消费者
func (c *Consumer) Start(ctx context.Context) error {
	// 创建消费者组
	if err := c.stream.CreateGroup(ctx, StreamName, GroupName); err != nil {
		return fmt.Errorf("create consumer group: %w", err)
	}

	logger.Info("print consumer started", zap.String("group", GroupName))

	// 开始消费
	c.stream.Consume(ctx, StreamName, GroupName, ConsumerName, c.handleMessage)
	return nil
}

// handleMessage 处理打印消息
func (c *Consumer) handleMessage(msgID string, data []byte) error {
	var task Task
	if err := json.Unmarshal(data, &task); err != nil {
		logger.Error("unmarshal print task failed",
			zap.String("msgID", msgID),
			zap.Error(err),
		)
		return nil // 格式错误不重试，直接跳过
	}

	// 带重试的打印执行
	var lastErr error
	for attempt := 0; attempt <= MaxRetry; attempt++ {
		if attempt > 0 {
			// 指数退避：2s, 4s, 8s
			backoff := time.Duration(1<<uint(attempt)) * time.Second
			time.Sleep(backoff)
			logger.Warn("print retry",
				zap.Int64("shopId", task.ShopID),
				zap.Int64("orderId", task.OrderID),
				zap.Int("attempt", attempt),
			)
		}

		if err := c.printer.Print(context.Background(), &task); err != nil {
			lastErr = err
			continue
		}

		// 打印成功
		logger.Info("print success",
			zap.Int64("shopId", task.ShopID),
			zap.Int64("orderId", task.OrderID),
			zap.String("orderNo", task.OrderNo),
		)
		return nil
	}

	// 所有重试失败，移入死信队列
	logger.Error("print failed after all retries, moving to dead letter",
		zap.Int64("shopId", task.ShopID),
		zap.Int64("orderId", task.OrderID),
		zap.Error(lastErr),
	)

	deadStream := fmt.Sprintf("print:dead_letter:%d", task.ShopID)
	ctx := context.Background()
	if err := c.stream.MoveToDead(ctx, StreamName, deadStream, GroupName, msgID, data); err != nil {
		logger.Error("move to dead letter failed", zap.Error(err))
	}

	return nil // 已处理（移入死信），不再重试
}
