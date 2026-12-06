package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/canonflow/ride-sharing/shared/contracts"
)

func handleTripPreview(w http.ResponseWriter, r *http.Request) {
	var reqBody previewTrip

	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "Failed to parse JSON Data", http.StatusBadRequest)
	}
	log.Println(reqBody.UserID)

	defer r.Body.Close()

	// Validation
	if reqBody.UserID == "" {
		http.Error(w, "User ID is required", http.StatusBadRequest)
		return
	}

	// TODO: Call trip service
	response := contracts.APIResponse{
		Data:  "OK",
		Error: nil,
	}
	writeJSON(w, http.StatusCreated, response)
}
