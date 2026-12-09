package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/andreasrobert/stockflow/backend/internal/model"
)

func TestAdjustStockInsufficient(t *testing.T) {
	s, pool := newTestStore(t)
	id := insertProduct(t, pool, "TEST-001", 5)

	_, err := s.AdjustStock(context.Background(), id, model.MovementOut, 6, nil)

	var insufficientErr *model.InsufficientStockError

	// Should fail with InsufficientStockError
	if !errors.As(err, &insufficientErr) {
		t.Fatalf("expected InsufficientStockError, got: %v", err)
	}

	// Error should report the 5 still in stock
	if insufficientErr.Available != 5 {
		t.Errorf("available: got %d, want 5", insufficientErr.Available)
	}

	// Stock should still be 5
	if got := stockOf(t, pool, id); got != 5 {
		t.Errorf("stock: got %d, want 5 (should be unchanged)", got)
	}

	// No movement row should be saved
	if got := movementCount(t, pool, id); got != 0 {
		t.Errorf("movements: got %d, want 0 (nothing should be saved)", got)
	}
}

func TestAdjustStockOut(t *testing.T) {
	s, pool := newTestStore(t)
	id := insertProduct(t, pool, "TEST-001", 5)

	movement, err := s.AdjustStock(context.Background(), id, model.MovementOut, 3, nil)

	// Should succeed, there is enough stock
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	// Returned movement should match the request
	if movement.ProductID != id || movement.Type != model.MovementOut || movement.Qty != 3 {
		t.Errorf("movement: got %+v, want product %d, type out, qty 3", movement, id)
	}

	// Stock should drop from 5 to 2
	if got := stockOf(t, pool, id); got != 2 {
		t.Errorf("stock: got %d, want 2", got)
	}

	// Exactly one movement row should be saved
	if got := movementCount(t, pool, id); got != 1 {
		t.Errorf("movements: got %d, want 1", got)
	}
}
