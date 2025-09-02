package handler

import (
	"context"
	"encoding/json"
	"l0/internal/db"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

func OrderHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orderID := strings.TrimPrefix(r.URL.Path, "/order/")
		if orderID == "" {
			http.Error(w, "order_uid is required", http.StatusBadRequest)
			return
		}
		order, err := db.GetOrderByUID(context.Background(), pool, orderID)
		if err != nil {
			http.Error(w, "order not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(order)
	}
}
