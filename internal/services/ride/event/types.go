package event

import (
	"math"
	"time"
)

// Payload types for incoming messages

type driverResponsePayload struct {
	RideID         string                 `json:"ride_id"`
	DriverID       string                 `json:"driver_id"`
	Accepted       bool                   `json:"accepted"`
	DriverLocation *driverLocationPayload `json:"driver_location,omitempty"`
	Timestamp      time.Time              `json:"timestamp"`
}

type driverLocationPayload struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type locationUpdatePayload struct {
	DriverID       string          `json:"driver_id"`
	RideID         string          `json:"ride_id,omitempty"`
	Location       locationPayload `json:"location"`
	SpeedKmh       float64         `json:"speed_kmh"`
	HeadingDegrees float64         `json:"heading_degrees"`
	Timestamp      time.Time       `json:"timestamp"`
}

type locationPayload struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// Payload types for outgoing WebSocket messages

type passengerNotification struct {
	Type           string           `json:"type"`
	RideID         string           `json:"ride_id"`
	RideNumber     string           `json:"ride_number"`
	Status         string           `json:"status"`
	DriverInfo     *driverInfo      `json:"driver_info,omitempty"`
	DriverLocation *locationPayload `json:"driver_location,omitempty"`
	Message        string           `json:"message,omitempty"`
}

type driverInfo struct {
	DriverID string      `json:"driver_id"`
	Name     string      `json:"name"`
	Rating   float64     `json:"rating"`
	Vehicle  vehicleInfo `json:"vehicle"`
}

type vehicleInfo struct {
	Make  string `json:"make"`
	Model string `json:"model"`
	Color string `json:"color"`
	Plate string `json:"plate"`
}

type passengerLocationUpdate struct {
	Type               string          `json:"type"`
	RideID             string          `json:"ride_id"`
	DriverLocation     locationPayload `json:"driver_location"`
	SpeedKmh           float64         `json:"speed_kmh,omitempty"`
	HeadingDegrees     float64         `json:"heading_degrees,omitempty"`
	EstimatedArrival   *time.Time      `json:"estimated_arrival,omitempty"`
	DistanceToPickupKm *float64        `json:"distance_to_pickup_km,omitempty"`
}

// Helper function to calculate distance between two coordinates (Haversine formula)
func calculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadius = 6371.0 // km

	lat1Rad := lat1 * (math.Pi / 180.0)
	lat2Rad := lat2 * (math.Pi / 180.0)
	deltaLat := (lat2 - lat1) * (math.Pi / 180.0)
	deltaLon := (lon2 - lon1) * (math.Pi / 180.0)

	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(deltaLon/2)*math.Sin(deltaLon/2)
	c := 2.0 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadius * c
}
