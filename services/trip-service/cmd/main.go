package main

import (
	"log"
	"net/http"

	"github.com/canonflow/ride-sharing/services/trip-service/internal/api"
	"github.com/canonflow/ride-sharing/shared/env"
)

var httpAddr = env.GetString("HTTP_ADDR", ":8083")

func main() {
	log.Println("Starting Trip Service")

	mux := http.NewServeMux()
	mux.HandleFunc("POST /preview", api.HandleTripPreview)

	server := &http.Server{
		Addr:    httpAddr,
		Handler: mux,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Printf("HTTP Server Error: %v", err)
	}
}
