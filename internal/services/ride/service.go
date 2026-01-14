package ride

import (
	"context"
	"encoding/json"
	"fmt"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/geo"
	"ride-hail/pkg/mq"
	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/uuid"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RideEventPublisher = mq.RideEventPublisher

type RideService struct {
	queries   *sqlc.Queries
	db        *pgxpool.Pool
	publisher *RideEventPublisher
}

func NewRideService(db *pgxpool.Pool, queries *sqlc.Queries, publisher *RideEventPublisher) *RideService {
	return &RideService{
		db:        db,
		queries:   queries,
		publisher: publisher,
	}
}

type RideRate struct {
	Base   float64
	PerKm  float64
	PerMin float64
}

var Rates = map[string]RideRate{
	"ECONOMY": {500, 100, 50},
	"PREMIUM": {800, 120, 60},
	"XL":      {1000, 150, 75},
}

func (r *RideService) calculateFare(rideType string, km float64, minutes int) float64 {
	rate := Rates[rideType]
	return rate.Base +
		(km * rate.PerKm) +
		(float64(minutes) * rate.PerMin)
}

type CreateRideResponse struct {
	RideID                   uuid.UUID `json:"ride_id"`
	RideNumber               string    `json:"ride_number"`
	Status                   string    `json:"status"`
	EstimatedFare            float64   `json:"estimated_fare"`
	EstimatedDurationMinutes int       `json:"estimated_duration_minutes"`
	EstimatedDistanceKm      float64   `json:"estimated_distance_km"`
}

func (s *RideService) CreateRide(ctx context.Context, req CreateRideRequest) (CreateRideResponse, error) {
	distanceKm := geo.Distance(req.PickupLat, req.PickupLng, req.DestLat, req.DestLng)
	durationMin := int(distanceKm * 3)

	fare := s.calculateFare(req.VehicleType, distanceKm, durationMin)

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return CreateRideResponse{}, err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		} else {
			tx.Commit(ctx)
		}
	}()

	qTx := s.queries.WithTx(tx)

	counter, err := qTx.IncrementRideCounter(ctx, time.Now().UTC())
	ride_number := s.generateRideNumber(time.Now().UTC(), int(counter.Counter))

	if err != nil {
		return CreateRideResponse{}, fmt.Errorf("failed to increment counter: %w", err)
	}

	pickup, err := qTx.CreateCoordinate(ctx, sqlc.CreateCoordinateParams{
		EntityID:        req.PassengerID,
		EntityType:      core.UserRolePassenger.String(),
		Address:         req.PickupAddress,
		Latitude:        sqlc.NumericFromFloat(req.PickupLat),
		Longitude:       sqlc.NumericFromFloat(req.PickupLng),
		DistanceKm:      sqlc.NumericFromFloat(distanceKm),
		DurationMinutes: sqlc.Int4FromInt32(int32(durationMin)),
		FareAmount:      sqlc.NumericFromFloat(fare),
	})

	if err != nil {
		return CreateRideResponse{}, err
	}

	destination, err := qTx.CreateCoordinate(ctx, sqlc.CreateCoordinateParams{
		EntityID:   req.PassengerID,
		EntityType: core.UserRolePassenger.String(),
		Address:    req.DestAddress,
		Latitude:   sqlc.NumericFromFloat(req.DestLat),
		Longitude:  sqlc.NumericFromFloat(req.DestLng),
	})

	if err != nil {
		return CreateRideResponse{}, err
	}

	ride, err := qTx.CreateRide(ctx, sqlc.CreateRideParams{
		RideNumber:              ride_number,
		PassengerID:             req.PassengerID,
		VehicleType:             &req.VehicleType,
		EstimatedFare:           sqlc.NumericFromFloat(fare),
		PickupCoordinateID:      pickup.ID,
		DestinationCoordinateID: destination.ID,
	})
	if err != nil {
		return CreateRideResponse{}, err
	}

	err = qTx.CreateRideEvent(ctx, sqlc.CreateRideEventParams{
		RideID:    ride.ID,
		EventType: core.RideEventRequested.String(),
		EventData: json.RawMessage(`{"status":"REQUESTED"}`),
	})

	if err != nil {
		return CreateRideResponse{}, err
	}

	err = tx.Commit(ctx)

	if err != nil {
		return CreateRideResponse{}, err
	}

	// Publish ride request event to RabbitMQ for driver matching
	if s.publisher != nil {
		rideRequestMsg := map[string]interface{}{
			"ride_id":        ride.ID.String(),
			"ride_number":    ride.RideNumber,
			"passenger_id":   req.PassengerID.String(),
			"vehicle_type":   req.VehicleType,
			"pickup_lat":     req.PickupLat,
			"pickup_lng":     req.PickupLng,
			"pickup_addr":    req.PickupAddress,
			"dest_lat":       req.DestLat,
			"dest_lng":       req.DestLng,
			"dest_addr":      req.DestAddress,
			"estimated_fare": fare,
			"requested_at":   time.Now().UTC(),
		}
		if pubErr := s.publisher.PublishRideRequest(ctx, req.VehicleType, rideRequestMsg); pubErr != nil {
			// Log error but don't fail the request - ride is already created
			fmt.Printf("Warning: failed to publish ride request event: %v\n", pubErr)
		}
	}

	return CreateRideResponse{
		RideID:                   ride.ID,
		RideNumber:               ride.RideNumber,
		Status:                   *ride.Status,
		EstimatedFare:            fare,
		EstimatedDurationMinutes: durationMin,
		EstimatedDistanceKm:      distanceKm,
	}, nil
}

func (s *RideService) generateRideNumber(date time.Time, counter int) string {
	datePart := date.Format("20060102")
	seq := fmt.Sprintf("%03d", counter)
	return fmt.Sprintf("RIDE_%s_%s", datePart, seq)
}
