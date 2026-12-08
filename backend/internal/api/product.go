package api

import (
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
		q := r.URL.Query()
		search := strings.TrimSpace(q.Get("search"))

		page, _ := strconv.Atoi(q.Get("page"))
		if page < 1 {
			page = 1
		}

		limit, _ := strconv.Atoi(q.Get("limit"))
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
