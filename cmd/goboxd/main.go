package main

import (
	"log"
	"net/http"
	"goboxd/internal/config"
	"goboxd/internal/handler"
)

func main() {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	handler.InitWorkerPool(4, 100)
	mux := handler.SetupRoutes(cfg)

	log.Println("Starting server on port 8080...")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}