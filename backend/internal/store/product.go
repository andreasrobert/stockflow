package store

import (
	"context"
	"fmt"

	"github.com/andreasrobert/stockflow/backend/internal/model"
	"github.com/jackc/pgx/v5"
)

func (s *Store) ListProducts(ctx context.Context, search string, page, limit int) ([]model.Product, int, error) {
	var total int
	err := s.pool.QueryRow(ctx, `
			SELECT count(*)
			FROM products p
			WHERE $1 = ''
			OR p.sku ILIKE '%' || $1 || '%'
			OR p.name ILIKE '%' || $1 || '%'
		`,
		search,
	).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	offset := (page - 1) * limit
	rows, err := s.pool.Query(ctx, `
		SELECT p.id, p.sku, p.name, p.price, p.stock, p.is_active, p.created_at,(
			SELECT max(m.created_at)
		FROM stock_movements m
		WHERE m.product_id = p.id) AS last_movement_at
		FROM products p
		WHERE $1 = ''
		OR p.sku ILIKE '%' || $1 || '%'
		OR p.name ILIKE '%' || $1 || '%'
		ORDER BY
			p.id
		LIMIT $2 OFFSET $3
	`,
		search, limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list products: %w", err)
	}

	products, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.Product])
	if err != nil {
		return nil, 0, fmt.Errorf("scan products: %w", err)
	}
	return products, total, nil
}
