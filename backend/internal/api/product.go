package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/andreasrobert/stockflow/backend/internal/model"
	"github.com/andreasrobert/stockflow/backend/internal/store"
)

type listProductsResponse struct {
	Data  []model.Product `json:"data"`
	Page  int             `json:"page"`
	Limit int             `json:"limit"`
	Total int             `json:"total"`
}

func handleListProducts(st *store.Store, logger *log.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		search := strings.TrimSpace(query.Get("search"))

		page, _ := strconv.Atoi(query.Get("page"))
		if page < 1 {
			page = 1
		}

		limit, _ := strconv.Atoi(query.Get("limit"))
		if limit < 1 {
			limit = 20
		}
		if limit > 100 {
			limit = 100
		}

		products, total, err := st.ListProducts(r.Context(), search, page, limit)
		if err != nil {
			logger.Printf("list products: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{
				"error": map[string]string{"code": "INTERNAL", "message": "internal server error"},
			})
			return
		}

		resp := listProductsResponse{Data: products, Page: page, Limit: limit, Total: total}
		if err := writeJSON(w, http.StatusOK, resp); err != nil {
			logger.Printf("list products: write response: %v", err)
		}
	}
}

type adjustStockRequest struct {
	Type string  `json:"type"`
	Qty  int     `json:"qty"`
	Note *string `json:"note"`
}

func handleAdjustStock(st *store.Store, logger *log.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "invalid product id", nil)
			return
		}

		var req adjustStockRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_BODY", `request body must be valid JSON, e.g. {"type": "in", "qty": 1, "note": "restock"}`, nil)
			return
		}
		if req.Type != model.MovementIn && req.Type != model.MovementOut {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", `type must be "in" or "out"`, nil)
			return
		}
		if req.Qty < 1 {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "qty must be an integer greater than 0", nil)
			return
		}

		movement, err := st.AdjustStock(r.Context(), id, req.Type, req.Qty, req.Note)

		var insufficientErr *model.InsufficientStockError
		switch {
		case errors.Is(err, model.ErrProductNotFound):
			writeError(w, http.StatusNotFound, "NOT_FOUND", "product not found", nil)
		case errors.As(err, &insufficientErr):
			writeError(w, http.StatusConflict, "INSUFFICIENT_STOCK", insufficientErr.Error(), map[string]any{
				"sku":       insufficientErr.SKU,
				"available": insufficientErr.Available,
			})
		case err != nil:
			logger.Printf("adjust stock: %v", err)
			writeError(w, http.StatusInternalServerError, "INTERNAL", "internal server error", nil)
		default:
			writeJSON(w, http.StatusCreated, movement)
		}
	}
}
