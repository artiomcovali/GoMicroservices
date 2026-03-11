package models

import "time"

type Ride struct {
	ID          int       `json:"id"`
	RiderID     int       `json:"rider_id"`
	DriverID    *int      `json:"driver_id,omitempty"`
	PickupLat   float64   `json:"pickup_lat"`
	PickupLng   float64   `json:"pickup_lng"`
	DropoffLat  float64   `json:"dropoff_lat"`
	DropoffLng  float64   `json:"dropoff_lng"`
	Status      string    `json:"status"` // "requested", "accepted", "in_progress", "completed", "cancelled"
	Fare        *float64  `json:"fare,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

type CreateRideRequest struct {
	PickupLat  float64 `json:"pickup_lat"`
	PickupLng  float64 `json:"pickup_lng"`
	DropoffLat float64 `json:"dropoff_lat"`
	DropoffLng float64 `json:"dropoff_lng"`
}

type UpdateRideRequest struct {
	Status string `json:"status"`
}
