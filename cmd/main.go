package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"l0/internal/cache"
	"l0/internal/db"
	"l0/internal/handler"
	"l0/internal/kafka"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	// Инициализация БД
	pool := db.NewPool(context.Background())
	defer pool.Close()
	log.Println("Connected to PostgreSQL!")

	// Создаём кэш заказов
	orderCache := cache.NewOrderCache(pool)

	// Загружаем все заказы из БД в кэш с отдельным контекстом
	cacheCtx, cacheCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cacheCancel()

	if err := orderCache.LoadFromDB(cacheCtx); err != nil {
		log.Printf("Ошибка при загрузке кэша: %v", err)
	} else {
		log.Println("Кэш успешно загружен из БД")
	}

	// Запускаем Kafka consumer в отдельной горутине
	go func() {
		bgCtx, bgCancel := context.WithCancel(context.Background())
		defer bgCancel()

		// Получаем адрес Kafka из переменных окружения
		kafkaBroker := os.Getenv("KAFKA_BROKER")
		if kafkaBroker == "" {
			kafkaBroker = "localhost:9092" // значение по умолчанию
		}

		if err := kafka.StartConsumer(bgCtx, pool, []string{kafkaBroker}, "orders", "l0-consumer"); err != nil {
			log.Printf("Kafka consumer error: %v", err)
		}
	}()

	// Регистрируем обработчики
	http.HandleFunc("/order", handler.OrderHandler(pool, orderCache))
	http.HandleFunc("/order/", handler.OrderHandler(pool, orderCache))
	http.Handle("/", http.FileServer(http.Dir("./web")))

	log.Println("Order service started on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
