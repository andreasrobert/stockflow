package model

import (
	"errors"
	"fmt"
)

var ErrProductNotFound = errors.New("product not found")

type InsufficientStockError struct {
	SKU       string
	Available int
}

func (e *InsufficientStockError) Error() string {
	return fmt.Sprintf("insufficient stock for %s: %d available", e.SKU, e.Available)
}
