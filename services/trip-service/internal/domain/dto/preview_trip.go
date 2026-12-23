package dto

import "github.com/canonflow/ride-sharing/shared/types"

type PreviewTrip struct {
	UserID      string           `json:"userID"`
	Pickup      types.Coordinate `json:"pickup"`
	Destination types.Coordinate `json:"destination"`
}
