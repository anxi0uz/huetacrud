package main

import (
	"huetcrud/internal/handlers"
	"huetcrud/internal/storage"
	"huetcrud/pkg"
	"log"
	"log/slog"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		slog.Error("No dotenv found")
	}

	pool, err := storage.NewConnectionPool(pkg.GetConnectionString())
	if err != nil {
		slog.Error(err.Error())
	}

	storage := storage.NewHuetaStorage(pool)
	handler := handlers.NewHandler(storage)

	router := handlers.NewRouter(handler)
	slog.Info("Starting on 8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}
