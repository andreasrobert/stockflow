package store_test

import (
	"context"
	"os"
	"testing"

	"github.com/andreasrobert/stockflow/backend/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

// newTestStore connects to the test DB and empties every table.
func newTestStore(t *testing.T) (*store.Store, *pgxpool.Pool) {
	t.Helper()

	// go test runs in internal/store/, so the .env is two levels up
	// TODO: dynamically find .env (https://github.com/joho/godotenv/issues/126)
	_ = godotenv.Load("../../.env")
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping DB tests")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	t.Cleanup(pool.Close)

	// Empties every table
	_, err = pool.Exec(ctx, `
			TRUNCATE products, stock_movements, sales_orders, sales_order_items
			RESTART IDENTITY CASCADE
		`)
	if err != nil {
		t.Fatalf("truncate test tables: %v", err)
	}
	return store.New(pool), pool
}
