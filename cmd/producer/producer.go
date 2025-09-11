package main

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

func main() {
	broker := "localhost:9092"
	topic := "orders"

	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers:  []string{broker},
		Topic:    topic,
		Balancer: &kafka.LeastBytes{},
	})
	defer writer.Close()

	order := map[string]interface{}{
		"order_uid":    "test123",
		"track_number": "TRACK123",
		"entry":        "test",
		"delivery": map[string]interface{}{
			"order_uid": "test123",
			"name":      "Test User",
			"phone":     "+1234567890",
			"zip":       "12345",
			"city":      "Test City",
			"address":   "Test Address",
			"region":    "Test Region",
			"email":     "test@example.com",
		},
		"payment": map[string]interface{}{
			"order_uid":     "test123",
			"transaction":   "test123",
			"request_id":    "",
			"currency":      "USD",
			"provider":      "testpay",
			"amount":        100,
			"payment_dt":    1637907727,
			"bank":          "test",
			"delivery_cost": 10,
			"goods_total":   90,
			"custom_fee":    0,
		},
		"items": []map[string]interface{}{
			{
				"order_uid":    "test123",
				"chrt_id":      1111,
				"track_number": "TRACK123",
				"price":        90,
				"rid":          "test1111",
				"name":         "Test Item",
				"sale":         0,
				"size":         "M",
				"total_price":  90,
				"nm_id":        1111,
				"brand":        "Test Brand",
				"status":       202,
			},
		},
		"locale":             "en",
		"internal_signature": "",
		"customer_id":        "test123",
		"delivery_service":   "test",
		"shardkey":           "1",
		"sm_id":              1,
		"date_created":       "2021-11-26T06:22:19Z",
		"oof_shard":          "1",
	}

	value, err := json.Marshal(order)
	if err != nil {
		log.Fatalf("Ошибка сериализации заказа: %v", err)
	}

	msg := kafka.Message{
		Key:   []byte("test123"),
		Value: value,
		Time:  time.Now(),
	}

	err = writer.WriteMessages(context.Background(), msg)
	if err != nil {
		log.Fatalf("Ошибка отправки сообщения в Kafka: %v", err)
	}

	log.Println("Сообщение успешно отправлено в Kafka!")
}

