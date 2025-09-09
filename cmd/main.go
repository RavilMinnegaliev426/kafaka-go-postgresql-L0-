package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"l0/internal/cache"
	"l0/internal/db"
	"l0/internal/handler"
	"l0/internal/kafka"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool := db.NewPool(ctx)
	defer pool.Close()
	log.Println("Connected to PostgreSQL!")

	// Создаём кэш заказов
	orderCache := cache.NewOrderCache(pool)

	// Загружаем все заказы из БД в кэш
	if err := orderCache.LoadFromDB(ctx); err != nil {
		log.Printf("Ошибка при загрузке кэша: %v", err)
	} else {
		log.Println("Кэш успешно загружен из БД")
	}

	// Запускаем Kafka consumer
	bgCtx, bgCancel := context.WithCancel(context.Background())
	defer bgCancel()
	if err := kafka.StartConsumer(bgCtx, pool, []string{"localhost:9092"}, "orders", "l0-consumer"); err != nil {
		log.Printf("Kafka consumer error: %v", err)
	}

	// Регистрируем обработчики
	http.HandleFunc("/order", handler.OrderHandler(pool, orderCache))
	http.HandleFunc("/order/", handler.OrderHandler(pool, orderCache))
	http.Handle("/", http.FileServer(http.Dir("./web")))

	log.Println("Order service started on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
