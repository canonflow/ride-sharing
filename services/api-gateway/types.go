package main

import "github.com/canonflow/ride-sharing/shared/types"

type previewTrip struct {
	UserID      string           `json:"userID"`
	Pickup      types.Coordinate `json:"pickup"`
	Destination types.Coordinate `json:"destination"`
}
