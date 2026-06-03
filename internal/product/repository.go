package product

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Repository 商品数据访问层
type Repository struct {
	db *sql.DB
}

// NewRepository 创建 Repository
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Create 创建商品
func (r *Repository) Create(ctx context.Context, p *Product) error {
	query := `INSERT INTO products (id, shop_id, name, price, stock, category_id, image, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx, query,
		p.ID, p.ShopID, p.Name, p.Price, p.Stock, p.CategoryID, p.Image, p.Status, now, now)
	if err != nil {
		return fmt.Errorf("insert product: %w", err)
	}
	p.CreatedAt = now
	p.UpdatedAt = now
	return nil
}

// GetByID 根据 ID 和 shop_id 查询商品
func (r *Repository) GetByID(ctx context.Context, shopID, productID int64) (*Product, error) {
	query := `SELECT id, shop_id, name, price, stock, category_id, image, status, created_at, updated_at
		FROM products WHERE id = ? AND shop_id = ?`

	var p Product
	err := r.db.QueryRowContext(ctx, query, productID, shopID).Scan(
		&p.ID, &p.ShopID, &p.Name, &p.Price, &p.Stock,
		&p.CategoryID, &p.Image, &p.Status, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("query product: %w", err)
	}
	return &p, nil
}

// List 分页查询商品列表
func (r *Repository) List(ctx context.Context, shopID int64, req *ListReq) ([]*Product, int64, error) {
	var conditions []string
	var args []interface{}

	conditions = append(conditions, "shop_id = ?")
	args = append(args, shopID)

	if req.CategoryID > 0 {
		conditions = append(conditions, "category_id = ?")
		args = append(args, req.CategoryID)
	}
	if req.Status != nil {
		conditions = append(conditions, "status = ?")
		args = append(args, *req.Status)
	}

	where := strings.Join(conditions, " AND ")

	// 查询总数
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM products WHERE %s", where)
	var total int64
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	if total == 0 {
		return []*Product{}, 0, nil
	}

	// 查询列表
	offset := (req.Page - 1) * req.PageSize
	listQuery := fmt.Sprintf(
		`SELECT id, shop_id, name, price, stock, category_id, image, status, created_at, updated_at
		FROM products WHERE %s ORDER BY created_at DESC LIMIT ? OFFSET ?`, where)

	listArgs := append(args, req.PageSize, offset)
	rows, err := r.db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	var products []*Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.ShopID, &p.Name, &p.Price, &p.Stock,
			&p.CategoryID, &p.Image, &p.Status, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, &p)
	}

	return products, total, nil
}

// Update 更新商品
func (r *Repository) Update(ctx context.Context, shopID, productID int64, req *UpdateReq) error {
	var sets []string
	var args []interface{}

	if req.Name != nil {
		sets = append(sets, "name = ?")
		args = append(args, *req.Name)
	}
	if req.Price != nil {
		sets = append(sets, "price = ?")
		args = append(args, *req.Price)
	}
	if req.Stock != nil {
		sets = append(sets, "stock = ?")
		args = append(args, *req.Stock)
	}
	if req.CategoryID != nil {
		sets = append(sets, "category_id = ?")
		args = append(args, *req.CategoryID)
	}
	if req.Image != nil {
		sets = append(sets, "image = ?")
		args = append(args, *req.Image)
	}
	if req.Status != nil {
		sets = append(sets, "status = ?")
		args = append(args, *req.Status)
	}

	if len(sets) == 0 {
		return nil
	}

	sets = append(sets, "updated_at = ?")
	args = append(args, time.Now().UTC())

	args = append(args, productID, shopID)
	query := fmt.Sprintf("UPDATE products SET %s WHERE id = ? AND shop_id = ?", strings.Join(sets, ", "))

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update product: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("product not found")
	}
	return nil
}

// Delete 删除商品（软删除：设为下架）
func (r *Repository) Delete(ctx context.Context, shopID, productID int64) error {
	query := `UPDATE products SET status = 0, updated_at = ? WHERE id = ? AND shop_id = ?`
	result, err := r.db.ExecContext(ctx, query, time.Now().UTC(), productID, shopID)
	if err != nil {
		return fmt.Errorf("delete product: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("product not found")
	}
	return nil
}
