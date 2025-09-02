package main

import (
	"context"
	"l0/internal/db"
	"log"
	"net/http"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool := db.NewPool(ctx)
	defer pool.Close()
	log.Println("Connected to PostgreSQL!")

	http.HandleFunc("/order/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Order handler stub"))
	})
	log.Println("Order service started on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
