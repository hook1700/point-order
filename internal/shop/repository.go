package shop

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Repository 商户数据访问层
type Repository struct {
	db *sql.DB
}

// NewRepository 创建 Repository
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Create 创建商户
func (r *Repository) Create(ctx context.Context, shop *Shop) error {
	query := `INSERT INTO shops (id, name, phone, password, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`

	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx, query,
		shop.ID, shop.Name, shop.Phone, shop.Password, shop.Status, now, now)
	if err != nil {
		return fmt.Errorf("insert shop: %w", err)
	}
	shop.CreatedAt = now
	shop.UpdatedAt = now
	return nil
}

// GetByPhone 根据手机号查询商户
func (r *Repository) GetByPhone(ctx context.Context, phone string) (*Shop, error) {
	query := `SELECT id, name, phone, password, status, created_at, updated_at
		FROM shops WHERE phone = ?`

	var shop Shop
	err := r.db.QueryRowContext(ctx, query, phone).Scan(
		&shop.ID, &shop.Name, &shop.Phone, &shop.Password,
		&shop.Status, &shop.CreatedAt, &shop.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("query shop by phone: %w", err)
	}
	return &shop, nil
}

// GetByID 根据 ID 查询商户
func (r *Repository) GetByID(ctx context.Context, id int64) (*Shop, error) {
	query := `SELECT id, name, phone, password, status, created_at, updated_at
		FROM shops WHERE id = ?`

	var shop Shop
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&shop.ID, &shop.Name, &shop.Phone, &shop.Password,
		&shop.Status, &shop.CreatedAt, &shop.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("query shop by id: %w", err)
	}
	return &shop, nil
}
