package handler

import (
	"context"
	"encoding/json"
	"l0/internal/cache"
	"l0/internal/db"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func OrderHandler(pool *pgxpool.Pool, orderCache *cache.OrderCache) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		orderID := strings.TrimPrefix(r.URL.Path, "/order/")
		if orderID == "" {
			http.Error(w, "order_uid is required", http.StatusBadRequest)
			return
		}

		// Сначала проверяем кэш
		if order, exists := orderCache.GetOrder(orderID); exists {
			log.Printf("✅ Заказ %s найден в кэше за %v", orderID, time.Since(start))
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(order)
			return
		}

		// Если в кэше нет - получаем из БД
		log.Printf("🔄 Заказ %s не найден в кэше, ищем в БД", orderID)
		order, err := db.GetOrderByUID(context.Background(), pool, orderID)
		if err != nil {
			http.Error(w, "order not found: "+err.Error(), http.StatusNotFound)
			return
		}

		// Проверяем, был ли уже запрос этого заказа
		if orderCache.HasBeenRequested(orderID) {
			// Это второй запрос - добавляем в кэш
			orderCache.SetOrder(order)
			log.Printf("💾 Заказ %s добавлен в кэш при втором запросе за %v", orderID, time.Since(start))
		} else {
			// Это первый запрос - НЕ добавляем в кэш
			orderCache.MarkAsRequested(orderID)
			log.Printf("📝 Заказ %s получен из БД за %v (первый запрос, НЕ в кэш)", orderID, time.Since(start))
		}

		w.Header().Set("Content-Type", "application/json")
		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "  ")
		encoder.Encode(order)
	}
}
