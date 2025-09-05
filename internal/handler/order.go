package handler

import (
	"context"
	"encoding/json"
	"l0/internal/cache"
	"l0/internal/db"
	"l0/internal/model"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func OrderHandler(pool *pgxpool.Pool, orderCache *cache.OrderCache) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			// Приём JSON заказа и сохранение в БД
			var order model.Order
			if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
				http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
				return
			}
			if order.OrderUID == "" {
				http.Error(w, "order_uid is required", http.StatusBadRequest)
				return
			}
			if err := db.SaveOrder(r.Context(), pool, &order); err != nil {
				http.Error(w, "failed to save order: "+err.Error(), http.StatusInternalServerError)
				return
			}
			// По твоему правилу, в кэш добавим только при втором запросе GET
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"status": "saved", "order_uid": order.OrderUID})
			return
		}

		// GET поведение с кэшем
		start := time.Now()

		orderID := strings.TrimPrefix(r.URL.Path, "/order/")
		if orderID == "" {
			http.Error(w, "order_uid is required", http.StatusBadRequest)
			return
		}

		// Сначала проверяем кэш
		if order, exists := orderCache.GetOrder(orderID); exists {
			log.Printf("Заказ %s найден в кэше за %v", orderID, time.Since(start))
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(order)
			return
		}

		// Если в кэше нет - получаем из БД
		log.Printf("Заказ %s не найден в кэше, ищем в БД", orderID)
		order, err := db.GetOrderByUID(context.Background(), pool, orderID)
		if err != nil {
			http.Error(w, "order not found: "+err.Error(), http.StatusNotFound)
			return
		}

		// Проверяем, был ли уже запрос этого заказа
		if orderCache.HasBeenRequested(orderID) {
			// Это второй запрос - добавляем в кэш
			orderCache.SetOrder(order)
			log.Printf("Заказ %s добавлен в кэш при втором запросе за %v", orderID, time.Since(start))
		} else {
			// Это первый запрос - НЕ добавляем в кэш
			orderCache.MarkAsRequested(orderID)
			log.Printf("Заказ %s получен из БД за %v (первый запрос, НЕ в кэш)", orderID, time.Since(start))
		}

		w.Header().Set("Content-Type", "application/json")
		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "  ")
		encoder.Encode(order)
	}
}
