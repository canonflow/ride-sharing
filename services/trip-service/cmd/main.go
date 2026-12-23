package main

import (
	"log"
	"net/http"

	"github.com/canonflow/ride-sharing/services/trip-service/internal/api"
	"github.com/canonflow/ride-sharing/services/trip-service/internal/infrastructure/repository"
	"github.com/canonflow/ride-sharing/services/trip-service/internal/service"
	"github.com/canonflow/ride-sharing/shared/env"
)

var httpAddr = env.GetString("HTTP_ADDR", ":8083")

func main() {
	log.Println("Starting Trip Service")
	inMemoryRepo := repository.NewInMemoryRepository()
	svc := service.NewTripService(inMemoryRepo)
	httpHandler := api.HttpHandler{
		Service: svc,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /preview", httpHandler.HandleTripPreview)

	server := &http.Server{
		Addr:    httpAddr,
		Handler: mux,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Printf("HTTP Server Error: %v", err)
	}
}
