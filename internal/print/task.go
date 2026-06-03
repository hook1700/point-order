package print

import "time"

// Task 打印任务模型
type Task struct {
	ID       int64       `json:"id"`
	ShopID   int64       `json:"shopId"`
	OrderID  int64       `json:"orderId"`
	OrderNo  string      `json:"orderNo"`
	Items    []PrintItem `json:"items"`
	Status   int         `json:"status"` // 1=待打印 2=打印中 3=已完成 4=失败
	Retry    int         `json:"retry"`
	CreateAt time.Time   `json:"createdAt"`
}

// PrintItem 打印项
type PrintItem struct {
	Name     string `json:"name"`
	Price    int64  `json:"price"`
	Quantity int    `json:"quantity"`
	Amount   int64  `json:"amount"`
}

// 打印任务状态
const (
	TaskStatusPending    = 1
	TaskStatusPrinting   = 2
	TaskStatusCompleted  = 3
	TaskStatusFailed     = 4
)

// Stream 相关常量
const (
	StreamName   = "print:tasks"
	GroupName    = "print-workers"
	ConsumerName = "worker-1"
	MaxRetry     = 3
)
