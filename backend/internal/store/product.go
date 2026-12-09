package store

import (
	"context"
	"errors"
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
		ORDER BY p.id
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

func (s *Store) AdjustStock(ctx context.Context, productID int, movementType string, qty int, note *string) (model.StockMovement, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return model.StockMovement{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx) // undoes everything unless Commit ran; no-op after Commit

	delta := qty
	if movementType == model.MovementOut {
		delta = -qty
	}

	// The guard is inside the UPDATE: it only matches if the result stays >= 0.
	var newStock int
	err = tx.QueryRow(ctx, `
			UPDATE products
			SET
			stock = stock + $2
			WHERE id = $1
			AND stock + $2 >= 0
			RETURNING stock
		`,
		productID, delta,
	).Scan(&newStock)

	if errors.Is(err, pgx.ErrNoRows) {
		// Nothing updated: either the product doesn't exist, or not enough stock.
		var sku string
		var available int
		err := tx.QueryRow(ctx, `SELECT sku, stock FROM products WHERE id = $1`, productID).Scan(&sku, &available)
		if errors.Is(err, pgx.ErrNoRows) {
			return model.StockMovement{}, model.ErrProductNotFound
		}
		if err != nil {
			return model.StockMovement{}, fmt.Errorf("check product: %w", err)
		}
		return model.StockMovement{}, &model.InsufficientStockError{SKU: sku, Available: available}
	}
	if err != nil {
		return model.StockMovement{}, fmt.Errorf("update stock: %w", err)
	}

	var movement model.StockMovement
	err = tx.QueryRow(ctx, `
			INSERT INTO stock_movements (product_id, type, qty, note)
			VALUES ($1, $2, $3, $4)
			RETURNING id, product_id, type, qty, note, created_at
		`,
		productID, movementType, qty, note,
	).Scan(&movement.ID, &movement.ProductID, &movement.Type, &movement.Qty, &movement.Note, &movement.CreatedAt)
	if err != nil {
		return model.StockMovement{}, fmt.Errorf("insert movement: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return model.StockMovement{}, fmt.Errorf("commit: %w", err)
	}
	return movement, nil
}
