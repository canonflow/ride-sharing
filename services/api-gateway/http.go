package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/canonflow/ride-sharing/shared/contracts"
)

func handleTripPreview(w http.ResponseWriter, r *http.Request) {
	time.Sleep(time.Second * 9)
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
	body, _ := json.Marshal(map[string]any{
		"userID": reqBody.UserID,
		"pickup": map[string]float64{
			"latitude":  reqBody.Destination.Latitude,
			"longitude": reqBody.Pickup.Longitude,
		},
		"destination": map[string]float64{
			"latitude":  reqBody.Destination.Latitude,
			"longitude": reqBody.Destination.Longitude,
		},
	})

	req, _ := http.NewRequest(http.MethodPost, "http://trip-service:8083/preview", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: time.Second * 10}
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, fmt.Sprintf("Trip Preview Error: %v", err), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	// Get the response body
	body, err = io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("Trip Preview Error: %v", err), http.StatusInternalServerError)
		return
	}

	var data map[string]any

	err = json.Unmarshal(body, &data)
	if err != nil {
		http.Error(w, fmt.Sprintf("Trip Preview Error: %v", err), http.StatusInternalServerError)
		return
	}

	response := contracts.APIResponse{
		Data:  data,
		Error: nil,
	}
	writeJSON(w, http.StatusCreated, response)
}
