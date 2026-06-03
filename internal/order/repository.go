package order

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Repository 订单数据访问层
type Repository struct {
	db *sql.DB
}

// NewRepository 创建 Repository
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// CreateOrder 创建订单（本地事务：订单 + 明细）
func (r *Repository) CreateOrder(ctx context.Context, order *Order, items []*OrderItem) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// 插入订单主表
	now := time.Now().UTC()
	orderQuery := `INSERT INTO orders (id, shop_id, order_no, status, total_amount, item_count, remark, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err = tx.ExecContext(ctx, orderQuery,
		order.ID, order.ShopID, order.OrderNo, order.Status,
		order.TotalAmount, order.ItemCount, order.Remark, now, now)
	if err != nil {
		return fmt.Errorf("insert order: %w", err)
	}

	// 批量插入订单明细
	if len(items) > 0 {
		itemQuery := `INSERT INTO order_items (id, order_id, shop_id, product_id, name, price, quantity, amount) VALUES `
		var values string
		var args []interface{}
		for i, item := range items {
			if i > 0 {
				values += ", "
			}
			values += "(?, ?, ?, ?, ?, ?, ?, ?)"
			args = append(args, item.ID, item.OrderID, item.ShopID,
				item.ProductID, item.Name, item.Price, item.Quantity, item.Amount)
		}
		_, err = tx.ExecContext(ctx, itemQuery+values, args...)
		if err != nil {
			return fmt.Errorf("insert order items: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	order.CreatedAt = now
	order.UpdatedAt = now
	return nil
}

// GetByID 查询订单
func (r *Repository) GetByID(ctx context.Context, shopID, orderID int64) (*Order, error) {
	query := `SELECT id, shop_id, order_no, status, total_amount, item_count, remark, created_at, updated_at
		FROM orders WHERE id = ? AND shop_id = ?`

	var order Order
	err := r.db.QueryRowContext(ctx, query, orderID, shopID).Scan(
		&order.ID, &order.ShopID, &order.OrderNo, &order.Status,
		&order.TotalAmount, &order.ItemCount, &order.Remark,
		&order.CreatedAt, &order.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("query order: %w", err)
	}
	return &order, nil
}

// GetItems 查询订单明细
func (r *Repository) GetItems(ctx context.Context, shopID, orderID int64) ([]*OrderItem, error) {
	query := `SELECT id, order_id, shop_id, product_id, name, price, quantity, amount
		FROM order_items WHERE order_id = ? AND shop_id = ?`

	rows, err := r.db.QueryContext(ctx, query, orderID, shopID)
	if err != nil {
		return nil, fmt.Errorf("query order items: %w", err)
	}
	defer rows.Close()

	var items []*OrderItem
	for rows.Next() {
		var item OrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ShopID,
			&item.ProductID, &item.Name, &item.Price, &item.Quantity, &item.Amount); err != nil {
			return nil, fmt.Errorf("scan order item: %w", err)
		}
		items = append(items, &item)
	}
	return items, nil
}
