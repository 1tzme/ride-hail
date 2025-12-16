package mq

import "time"

type RideRequestMessage struct {
	RideID              string    `json:"ride_id"`
	RideNumber          string    `json:"ride_number"`
	PassengerID         string    `json:"passenger_id"`
	VehicleType         string    `json:"vehicle_type"`
	PickupLatitude      float64   `json:"pickup_latitude"`
	PickupLongitude     float64   `json:"pickup_longitude"`
	PickupAddress       string    `json:"pickup_address"`
	DestinationLatitude float64   `json:"destination_latitude"`
	DestinationLongitude float64  `json:"destination_longitude"`
	DestinationAddress  string    `json:"destination_address"`
	EstimatedFare       float64   `json:"estimated_fare"`
	RequestedAt         time.Time `json:"requested_at"`
}

type RideStatusMessage struct {
	RideID        string                 `json:"ride_id"`
	RideNumber    string                 `json:"ride_number"`
	PassengerID   string                 `json:"passenger_id"`
	DriverID      string                 `json:"driver_id,omitempty"`
	OldStatus     string                 `json:"old_status"`
	NewStatus     string                 `json:"new_status"`
	UpdatedAt     time.Time              `json:"updated_at"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
}

type DriverResponseMessage struct {
	RideID       string    `json:"ride_id"`
	DriverID     string    `json:"driver_id"`
	Accepted     bool      `json:"accepted"`
	Reason       string    `json:"reason,omitempty"`
	RespondedAt  time.Time `json:"responded_at"`
	DriverName   string    `json:"driver_name,omitempty"`
	VehicleInfo  string    `json:"vehicle_info,omitempty"`
}

type DriverStatusMessage struct {
	DriverID   string                 `json:"driver_id"`
	OldStatus  string                 `json:"old_status"`
	NewStatus  string                 `json:"new_status"`
	UpdatedAt  time.Time              `json:"updated_at"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

type LocationUpdateMessage struct {
	EntityID     string    `json:"entity_id"`
	EntityType   string    `json:"entity_type"` // "driver" or "passenger"
	Latitude     float64   `json:"latitude"`
	Longitude    float64   `json:"longitude"`
	Accuracy     float64   `json:"accuracy_meters,omitempty"`
	Speed        float64   `json:"speed_kmh,omitempty"`
	Heading      float64   `json:"heading_degrees,omitempty"`
	Timestamp    time.Time `json:"timestamp"`
	RideID       string    `json:"ride_id,omitempty"`
}

type RideMatchedMessage struct {
	RideID           string    `json:"ride_id"`
	RideNumber       string    `json:"ride_number"`
	PassengerID      string    `json:"passenger_id"`
	DriverID         string    `json:"driver_id"`
	DriverName       string    `json:"driver_name"`
	DriverRating     float64   `json:"driver_rating"`
	VehicleType      string    `json:"vehicle_type"`
	VehicleMake      string    `json:"vehicle_make"`
	VehicleModel     string    `json:"vehicle_model"`
	VehicleColor     string    `json:"vehicle_color"`
	VehiclePlate     string    `json:"vehicle_plate"`
	DriverLatitude   float64   `json:"driver_latitude"`
	DriverLongitude  float64   `json:"driver_longitude"`
	EstimatedArrival time.Time `json:"estimated_arrival"`
	MatchedAt        time.Time `json:"matched_at"`
}

type RideCompletedMessage struct {
	RideID          string    `json:"ride_id"`
	RideNumber      string    `json:"ride_number"`
	PassengerID     string    `json:"passenger_id"`
	DriverID        string    `json:"driver_id"`
	StartTime       time.Time `json:"start_time"`
	EndTime         time.Time `json:"end_time"`
	Duration        int       `json:"duration_minutes"`
	Distance        float64   `json:"distance_km"`
	EstimatedFare   float64   `json:"estimated_fare"`
	FinalFare       float64   `json:"final_fare"`
	CompletedAt     time.Time `json:"completed_at"`
}

type RideCancelledMessage struct {
	RideID            string    `json:"ride_id"`
	RideNumber        string    `json:"ride_number"`
	PassengerID       string    `json:"passenger_id"`
	DriverID          string    `json:"driver_id,omitempty"`
	CancelledBy       string    `json:"cancelled_by"`
	Reason            string    `json:"reason"`
	CancellationFee   float64   `json:"cancellation_fee,omitempty"`
	CancelledAt       time.Time `json:"cancelled_at"`
}