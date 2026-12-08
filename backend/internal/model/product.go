package model

import "time"

type Product struct {
	ID             int        `json:"id"`
	SKU            string     `json:"sku"`
	Name           string     `json:"name"`
	Price          int        `json:"price"`
	Stock          int        `json:"stock"`
	IsActive       bool       `json:"is_active"`
	CreatedAt      time.Time  `json:"created_at"`
	LastMovementAt *time.Time `json:"last_movement_at"`
}

const (
	MovementIn  = "in"
	MovementOut = "out"
)

type StockMovement struct {
	ID        int       `json:"id"`
	ProductID int       `json:"product_id"`
	Type      string    `json:"type"` // MovementIn or MovementOut
	Qty       int       `json:"qty"`
	Note      *string   `json:"note"` // column is nullable → pointer, nil = null
	CreatedAt time.Time `json:"created_at"`
}
