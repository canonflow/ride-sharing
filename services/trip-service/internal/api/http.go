package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/canonflow/ride-sharing/services/trip-service/internal/domain"
	"github.com/canonflow/ride-sharing/services/trip-service/internal/domain/dto"
	"github.com/canonflow/ride-sharing/services/trip-service/internal/infrastructure/repository"
	"github.com/canonflow/ride-sharing/services/trip-service/internal/service"
)

func HandleTripPreview(w http.ResponseWriter, r *http.Request) {
	log.Println("Handle Trip Preview")
	var reqBody dto.PreviewTrip

	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "Failed to parse JSON Data", http.StatusBadRequest)
	}
	defer r.Body.Close()

	ctx := context.Background()
	inMemoryRepo := repository.NewInMemoryRepository()
	svc := service.NewTripService(inMemoryRepo)

	fare := &domain.RideFareModel{
		UserID: reqBody.UserID,
	}
	t, err := svc.CreateTrip(ctx, fare)
	if err != nil {
		http.Error(w, fmt.Sprintf("Create Service: %v", err.Error()), http.StatusBadRequest)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(t)
}
