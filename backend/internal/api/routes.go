package api

import (
	"log"
	"net/http"

	"github.com/andreasrobert/stockflow/backend/internal/store"
)

func NewRouter(st *store.Store, logger *log.Logger) http.Handler {
	mux := http.NewServeMux()

	return mux
}
