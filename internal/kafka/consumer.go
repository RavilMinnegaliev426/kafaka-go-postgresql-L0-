package kafka

import (
	"context"
	"encoding/json"
	"l0/internal/cache"
	"l0/internal/db"
	"l0/internal/model"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/segmentio/kafka-go"
)

// StartConsumer запускает Kafka consumer для получения заказов
func StartConsumer(ctx context.Context, pool *pgxpool.Pool, brokers []string, topic, groupID string) error {
	// Создаем reader для Kafka
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})
	defer reader.Close()

	log.Printf("Kafka consumer started: topic=%s, group=%s, brokers=%v", topic, groupID, brokers)

	// Создаем кэш для consumer'а
	orderCache := cache.NewOrderCache(pool)

	for {
		select {
		case <-ctx.Done():
			log.Println("Kafka consumer stopping...")
			return ctx.Err()
		default:
			// Читаем сообщение из Kafka
			message, err := reader.ReadMessage(ctx)
			if err != nil {
				log.Printf("Error reading message: %v", err)
				continue
			}

			log.Printf("Received message: key=%s, value=%s", string(message.Key), string(message.Value))

			// Парсим JSON заказа
			var order model.Order
			if err := json.Unmarshal(message.Value, &order); err != nil {
				log.Printf("Error parsing order JSON: %v", err)
				continue
			}

			// Сохраняем заказ в БД
			if err := db.SaveOrder(ctx, pool, &order); err != nil {
				log.Printf("Error saving order to DB: %v", err)
				continue
			}

			// Добавляем заказ в кэш
			orderCache.SetOrder(&order)
			log.Printf("Order %s saved to DB and cached", order.OrderUID)
		}
	}
}
