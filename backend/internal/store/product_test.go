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
