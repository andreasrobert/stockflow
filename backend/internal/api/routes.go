package api

import (
	"log"
	"net/http"

	"github.com/andreasrobert/stockflow/backend/internal/store"
)

func NewRouter(st *store.Store, logger *log.Logger) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/products", handleListProducts(st, logger))
	mux.HandleFunc("POST /api/products/{id}/stock", handleAdjustStock(st, logger))

	return mux
}
