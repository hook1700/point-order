package print

import (
	"context"
	"fmt"
	"time"

	"point-order/pkg/logger"

	"go.uber.org/zap"
)

// Printer 打印机接口
type Printer interface {
	Print(ctx context.Context, task *Task) error
}

// CloudPrinter 云打印实现（实际对接打印机 API）
type CloudPrinter struct {
	apiURL  string
	timeout time.Duration
}

// NewCloudPrinter 创建云打印实例
func NewCloudPrinter(apiURL string) *CloudPrinter {
	return &CloudPrinter{
		apiURL:  apiURL,
		timeout: 5 * time.Second,
	}
}

// Print 执行打印
func (p *CloudPrinter) Print(ctx context.Context, task *Task) error {
	// TODO: 对接实际打印机 API
	// 当前为模拟实现，记录日志表示已打印
	logger.Info("cloud printer: executing print",
		zap.Int64("shopId", task.ShopID),
		zap.String("orderNo", task.OrderNo),
		zap.Int("itemCount", len(task.Items)),
	)

	// 模拟打印延迟
	// 实际实现时替换为 HTTP 调用打印机 API
	return nil
}

// ConsolePrinter 控制台打印（开发/测试用）
type ConsolePrinter struct{}

// NewConsolePrinter 创建控制台打印实例
func NewConsolePrinter() *ConsolePrinter {
	return &ConsolePrinter{}
}

// Print 打印到控制台
func (p *ConsolePrinter) Print(ctx context.Context, task *Task) error {
	fmt.Printf("\n========== 后厨打印单 ==========\n")
	fmt.Printf("订单号: %s\n", task.OrderNo)
	fmt.Printf("商户ID: %d\n", task.ShopID)
	fmt.Printf("--------------------------------\n")
	for _, item := range task.Items {
		fmt.Printf("%-12s x%d    ¥%.2f\n", item.Name, item.Quantity, float64(item.Amount)/100)
	}
	fmt.Printf("================================\n\n")
	return nil
}
