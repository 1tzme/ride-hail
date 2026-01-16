package driver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"sync"
	"time"

	"ride-hail/pkg/geo"
	"ride-hail/pkg/mq"
	"ride-hail/pkg/server"
	"ride-hail/pkg/sqlc"
	"ride-hail/pkg/uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultMatchRadiusKm   = 5.0
	defaultOfferTimeoutSec = 30
	defaultSpeedKmh        = 30.0
	locationRateLimit      = 3 * time.Second
	driverEarningsRate     = 0.8
)

type DriverService struct {
	db                *pgxpool.Pool
	queries           *sqlc.Queries
	mqClient          *mq.Client
	driverPublisher   *mq.DriverEventPublisher
	locationPublisher *mq.LocationEventPublisher

	offerMu       sync.Mutex
	pendingOffers map[string]*offerWait

	locationMu         sync.Mutex
	lastLocationUpdate map[uuid.UUID]time.Time
}

type offerWait struct {
	driverID      uuid.UUID
	rideID        string
	correlationID string
	responseChan  chan driverOfferResponse
}

type driverOfferResponse struct {
	offerID        string
	rideID         string
	accepted       bool
	driverID       uuid.UUID
	currentLat     float64
	currentLng     float64
	responseTime   time.Time
	responseReason string
}

type nearbyDriver struct {
	ID          uuid.UUID
	Email       string
	Rating      float64
	Latitude    float64
	Longitude   float64
	DistanceKm  float64
	VehicleInfo *mq.VehicleInfo
}

type rideMatchRequest struct {
	RideID             string
	RideNumber         string
	VehicleType        string
	PickupLat          float64
	PickupLng          float64
	PickupAddress      string
	DestinationLat     float64
	DestinationLng     float64
	DestinationAddress string
	EstimatedFare      float64
	MaxDistanceKm      float64
	TimeoutSeconds     int
	CorrelationID      string
}

type wsEnvelope struct {
	Type string `json:"type"`
}

type wsRideResponse struct {
	Type            string `json:"type"`
	OfferID         string `json:"offer_id"`
	RideID          string `json:"ride_id"`
	Accepted        bool   `json:"accepted"`
	CurrentLocation struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"current_location"`
}

type wsLocationUpdate struct {
	Type           string  `json:"type"`
	Latitude       float64 `json:"latitude"`
	Longitude      float64 `json:"longitude"`
	AccuracyMeters float64 `json:"accuracy_meters"`
	SpeedKmh       float64 `json:"speed_kmh"`
	HeadingDegrees float64 `json:"heading_degrees"`
}

type wsRideOffer struct {
	Type                         string     `json:"type"`
	OfferID                      string     `json:"offer_id"`
	RideID                       string     `json:"ride_id"`
	RideNumber                   string     `json:"ride_number"`
	PickupLocation               wsLocation `json:"pickup_location"`
	DestinationLocation          wsLocation `json:"destination_location"`
	EstimatedFare                float64    `json:"estimated_fare"`
	DriverEarnings               float64    `json:"driver_earnings"`
	DistanceToPickupKm           float64    `json:"distance_to_pickup_km"`
	EstimatedRideDurationMinutes int        `json:"estimated_ride_duration_minutes"`
	ExpiresAt                    time.Time  `json:"expires_at"`
}

type wsLocation struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Address   string  `json:"address,omitempty"`
}

func NewDriverService(db *pgxpool.Pool, queries *sqlc.Queries, mqClient *mq.Client, driverPublisher *mq.DriverEventPublisher, locationPublisher *mq.LocationEventPublisher) *DriverService {
	return &DriverService{
		db:                 db,
		queries:            queries,
		mqClient:           mqClient,
		driverPublisher:    driverPublisher,
		locationPublisher:  locationPublisher,
		pendingOffers:      make(map[string]*offerWait),
		lastLocationUpdate: make(map[uuid.UUID]time.Time),
	}
}

func (s *DriverService) StartWebsocketListener(ctx context.Context, wsManager *server.Manager) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case message, ok := <-wsManager.ReadChannel():
			if !ok {
				return nil
			}
			if err := s.handleWebsocketMessage(ctx, message); err != nil {
				slog.Warn("failed to handle websocket message", "error", err)
			}
		}
	}
}

func (s *DriverService) HandleRideMatchMessage(ctx context.Context, message mq.Message, wsManager *server.Manager) error {
	request, err := parseRideMatchRequest(message.Body)
	if err != nil {
		return err
	}

	if request.MaxDistanceKm <= 0 {
		request.MaxDistanceKm = defaultMatchRadiusKm
	}
	if request.TimeoutSeconds <= 0 {
		request.TimeoutSeconds = defaultOfferTimeoutSec
	}

	drivers, err := s.findNearbyDrivers(ctx, request)
	if err != nil {
		return err
	}
	if len(drivers) == 0 {
		slog.Info("no drivers found for ride", "ride_id", request.RideID)
		return nil
	}

	for _, driver := range drivers {
		offerID := uuid.New().String()
		offer := wsRideOffer{
			Type:       "ride_offer",
			OfferID:    offerID,
			RideID:     request.RideID,
			RideNumber: request.RideNumber,
			PickupLocation: wsLocation{
				Latitude:  request.PickupLat,
				Longitude: request.PickupLng,
				Address:   request.PickupAddress,
			},
			DestinationLocation: wsLocation{
				Latitude:  request.DestinationLat,
				Longitude: request.DestinationLng,
				Address:   request.DestinationAddress,
			},
			EstimatedFare:                request.EstimatedFare,
			DriverEarnings:               request.EstimatedFare * driverEarningsRate,
			DistanceToPickupKm:           driver.DistanceKm,
			EstimatedRideDurationMinutes: estimateRideDurationMinutes(request.PickupLat, request.PickupLng, request.DestinationLat, request.DestinationLng),
			ExpiresAt:                    time.Now().UTC().Add(time.Duration(request.TimeoutSeconds) * time.Second),
		}

		payload, err := json.Marshal(offer)
		if err != nil {
			return fmt.Errorf("failed to marshal ride offer: %w", err)
		}

		responseChan := make(chan driverOfferResponse, 1)
		s.registerOffer(offerID, driver.ID, request.RideID, request.CorrelationID, responseChan)

		wsManager.WriteChannel() <- server.ResponseWs{
			Payload:    payload,
			ConsumerID: driver.ID,
		}

		select {
		case response := <-responseChan:
			s.unregisterOffer(offerID)

			if response.accepted {
				if err := s.handleDriverAccepted(ctx, request, driver, response); err != nil {
					return err
				}
				return nil
			}
			if response.responseReason == "" {
				response.responseReason = "declined"
			}
			if err := s.publishDriverResponse(ctx, request, driver, response); err != nil {
				return err
			}
		case <-time.After(time.Duration(request.TimeoutSeconds) * time.Second):
			s.unregisterOffer(offerID)
			timeoutResponse := driverOfferResponse{
				offerID:        offerID,
				rideID:         request.RideID,
				driverID:       driver.ID,
				accepted:       false,
				responseTime:   time.Now().UTC(),
				responseReason: "timeout",
			}
			if err := s.publishDriverResponse(ctx, request, driver, timeoutResponse); err != nil {
				return err
			}
		}
	}

	return nil
}

func (s *DriverService) HandleRideStatusMessage(ctx context.Context, message mq.Message) error {
	status, driverID, correlationID, err := parseRideStatusMessage(message.Body)
	if err != nil {
		return err
	}
	if driverID == "" {
		return nil
	}

	newStatus := mapRideStatusToDriverStatus(status)
	if newStatus == "" {
		return nil
	}

	if _, err := s.updateDriverStatus(ctx, driverID, newStatus, correlationID); err != nil {
		return err
	}
	return nil
}

func (s *DriverService) GoOnline(ctx context.Context, input OnlineInput) (OnlineOutput, error) {
	if input.DriverID == "" {
		return OnlineOutput{}, errors.New("driver_id is required")
	}

	if err := s.setDriverStatus(ctx, input.DriverID, "AVAILABLE", ""); err != nil {
		return OnlineOutput{}, err
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return OnlineOutput{}, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	var sessionID string
	if err = tx.QueryRow(ctx, "insert into driver_sessions (driver_id) values ($1) returning id", input.DriverID).Scan(&sessionID); err != nil {
		return OnlineOutput{}, err
	}

	if _, err = tx.Exec(ctx, "update coordinates set is_current = false, updated_at = now() where entity_id = $1 and entity_type = 'driver' and is_current = true", input.DriverID); err != nil {
		return OnlineOutput{}, err
	}

	var coordinateID string
	if err = tx.QueryRow(ctx, "insert into coordinates (entity_id, entity_type, address, latitude, longitude, is_current) values ($1, 'driver', $2, $3, $4, true) returning id", input.DriverID, "", input.Latitude, input.Longitude).Scan(&coordinateID); err != nil {
		return OnlineOutput{}, err
	}

	if err = tx.Commit(ctx); err != nil {
		return OnlineOutput{}, err
	}

	return OnlineOutput{
		SessionID: sessionID,
		Status:    "AVAILABLE",
	}, nil
}

func (s *DriverService) GoOffline(ctx context.Context, driverID string) (OfflineOutput, error) {
	if driverID == "" {
		return OfflineOutput{}, errors.New("driver_id is required")
	}

	var sessionID string
	var startedAt time.Time
	var totalRides int
	var totalEarnings float64

	err := s.db.QueryRow(ctx, "select id, started_at, total_rides, total_earnings from driver_sessions where driver_id = $1 and ended_at is null order by started_at desc limit 1", driverID).Scan(&sessionID, &startedAt, &totalRides, &totalEarnings)
	if err != nil && err != pgx.ErrNoRows {
		return OfflineOutput{}, err
	}

	if sessionID != "" {
		if _, err := s.db.Exec(ctx, "update driver_sessions set ended_at = now() where id = $1", sessionID); err != nil {
			return OfflineOutput{}, err
		}
	}

	if err := s.setDriverStatus(ctx, driverID, "OFFLINE", ""); err != nil {
		return OfflineOutput{}, err
	}

	durationHours := 0.0
	if !startedAt.IsZero() {
		durationHours = time.Since(startedAt).Hours()
	}

	return OfflineOutput{
		SessionID:      sessionID,
		DurationHours:  durationHours,
		RidesCompleted: totalRides,
		Earnings:       totalEarnings,
	}, nil
}

func (s *DriverService) UpdateLocation(ctx context.Context, input LocationUpdateInput) (LocationOutput, error) {
	if input.DriverID == "" {
		return LocationOutput{}, errors.New("driver_id is required")
	}
	if err := s.enforceLocationRateLimit(input.DriverID); err != nil {
		return LocationOutput{}, err
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return LocationOutput{}, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	var prevID string
	var prevLat float64
	var prevLng float64
	if err = tx.QueryRow(ctx, "select id, latitude, longitude from coordinates where entity_id = $1 and entity_type = 'driver' and is_current = true order by created_at desc limit 1", input.DriverID).Scan(&prevID, &prevLat, &prevLng); err != nil {
		if err != pgx.ErrNoRows {
			return LocationOutput{}, err
		}
		prevID = ""
	}

	if prevID != "" {
		if _, err = tx.Exec(ctx, "update coordinates set is_current = false, updated_at = now() where id = $1", prevID); err != nil {
			return LocationOutput{}, err
		}

		var rideID interface{}
		if input.RideID != nil {
			rideID = *input.RideID
		}

		if _, err = tx.Exec(ctx, "insert into location_history (coordinate_id, driver_id, latitude, longitude, accuracy_meters, speed_kmh, heading_degrees, ride_id) values ($1, $2, $3, $4, $5, $6, $7, $8)", prevID, input.DriverID, prevLat, prevLng, input.AccuracyMeters, input.SpeedKmh, input.HeadingDegrees, rideID); err != nil {
			return LocationOutput{}, err
		}
	}

	var coordinateID string
	var updatedAt time.Time
	if err = tx.QueryRow(ctx, "insert into coordinates (entity_id, entity_type, address, latitude, longitude, is_current) values ($1, 'driver', $2, $3, $4, true) returning id, updated_at", input.DriverID, "", input.Latitude, input.Longitude).Scan(&coordinateID, &updatedAt); err != nil {
		return LocationOutput{}, err
	}

	if err = tx.Commit(ctx); err != nil {
		return LocationOutput{}, err
	}

	if s.locationPublisher != nil {
		locationMsg := mq.LocationUpdateMessage{
			Timestamp:  time.Now().UTC(),
			EntityID:   input.DriverID,
			EntityType: "driver",
			Location: &mq.LocationCoordinates{
				Latitude:  input.Latitude,
				Longitude: input.Longitude,
			},
			Accuracy: input.AccuracyMeters,
			Speed:    input.SpeedKmh,
			Heading:  input.HeadingDegrees,
		}
		if input.RideID != nil {
			locationMsg.RideID = *input.RideID
		}
		if err := s.locationPublisher.PublishLocationUpdate(ctx, locationMsg); err != nil {
			slog.Warn("failed to publish location update", "error", err)
		}
	}

	return LocationOutput{
		CoordinateID: coordinateID,
		UpdatedAt:    updatedAt,
	}, nil
}

func (s *DriverService) StartRide(ctx context.Context, input StartRideInput) (StartRideOutput, error) {
	if input.DriverID == "" || input.RideID == "" {
		return StartRideOutput{}, errors.New("driver_id and ride_id are required")
	}

	if err := s.setDriverStatus(ctx, input.DriverID, "BUSY", ""); err != nil {
		return StartRideOutput{}, err
	}

	return StartRideOutput{
		RideID:    input.RideID,
		Status:    "IN_PROGRESS",
		StartedAt: time.Now().UTC(),
	}, nil
}

func (s *DriverService) CompleteRide(ctx context.Context, input CompleteRideInput) (CompleteRideOutput, error) {
	if input.DriverID == "" || input.RideID == "" {
		return CompleteRideOutput{}, errors.New("driver_id and ride_id are required")
	}

	if err := s.setDriverStatus(ctx, input.DriverID, "AVAILABLE", ""); err != nil {
		return CompleteRideOutput{}, err
	}

	return CompleteRideOutput{
		RideID:         input.RideID,
		Status:         "COMPLETED",
		CompletedAt:    time.Now().UTC(),
		DriverEarnings: 0,
	}, nil
}

func (s *DriverService) handleWebsocketMessage(ctx context.Context, message server.RequestWs) error {
	var envelope wsEnvelope
	if err := json.Unmarshal(message.Payload, &envelope); err != nil {
		return fmt.Errorf("invalid websocket payload: %w", err)
	}

	switch envelope.Type {
	case "ride_response":
		var response wsRideResponse
		if err := json.Unmarshal(message.Payload, &response); err != nil {
			return err
		}
		return s.handleRideResponse(message.ProducerID, response)
	case "location_update":
		var update wsLocationUpdate
		if err := json.Unmarshal(message.Payload, &update); err != nil {
			return err
		}
		_, err := s.UpdateLocation(ctx, LocationUpdateInput{
			DriverID:       message.ProducerID.String(),
			Latitude:       update.Latitude,
			Longitude:      update.Longitude,
			AccuracyMeters: update.AccuracyMeters,
			SpeedKmh:       update.SpeedKmh,
			HeadingDegrees: update.HeadingDegrees,
		})
		return err
	default:
		return nil
	}
}

func (s *DriverService) handleRideResponse(driverID uuid.UUID, response wsRideResponse) error {
	if response.OfferID == "" {
		return errors.New("missing offer_id in ride_response")
	}
	resp := driverOfferResponse{
		offerID:      response.OfferID,
		rideID:       response.RideID,
		accepted:     response.Accepted,
		driverID:     driverID,
		currentLat:   response.CurrentLocation.Latitude,
		currentLng:   response.CurrentLocation.Longitude,
		responseTime: time.Now().UTC(),
	}

	s.offerMu.Lock()
	defer s.offerMu.Unlock()
	waiter, ok := s.pendingOffers[response.OfferID]
	if !ok {
		return nil
	}
	if waiter.driverID != driverID {
		return errors.New("offer does not belong to driver")
	}

	select {
	case waiter.responseChan <- resp:
	default:
	}
	return nil
}

func (s *DriverService) registerOffer(offerID string, driverID uuid.UUID, rideID, correlationID string, ch chan driverOfferResponse) {
	s.offerMu.Lock()
	defer s.offerMu.Unlock()
	s.pendingOffers[offerID] = &offerWait{
		driverID:      driverID,
		rideID:        rideID,
		correlationID: correlationID,
		responseChan:  ch,
	}
}

func (s *DriverService) unregisterOffer(offerID string) {
	s.offerMu.Lock()
	defer s.offerMu.Unlock()
	delete(s.pendingOffers, offerID)
}

func (s *DriverService) handleDriverAccepted(ctx context.Context, request rideMatchRequest, driver nearbyDriver, response driverOfferResponse) error {
	if err := s.setDriverStatus(ctx, driver.ID.String(), "BUSY", request.CorrelationID); err != nil {
		return err
	}

	return s.publishDriverResponse(ctx, request, driver, response)
}

func (s *DriverService) publishDriverResponse(ctx context.Context, request rideMatchRequest, driver nearbyDriver, response driverOfferResponse) error {
	if s.driverPublisher == nil {
		return nil
	}

	etaMinutes := estimateArrivalMinutes(driver.DistanceKm, defaultSpeedKmh)
	location := &mq.LocationCoordinates{Latitude: driver.Latitude, Longitude: driver.Longitude}

	message := mq.DriverResponseMessage{
		RespondedAt:             time.Now().UTC(),
		RideID:                  request.RideID,
		DriverID:                driver.ID.String(),
		Accepted:                response.accepted,
		Reason:                  response.responseReason,
		EstimatedArrivalMinutes: etaMinutes,
		EstimatedArrival:        time.Now().UTC().Add(time.Duration(etaMinutes) * time.Minute),
		DriverLocation:          location,
		DriverInfo: &mq.DriverInfo{
			Name:    driver.Email,
			Rating:  driver.Rating,
			Vehicle: driver.VehicleInfo,
		},
		CorrelationID: request.CorrelationID,
	}

	return s.driverPublisher.PublishDriverResponse(ctx, request.RideID, message)
}

func (s *DriverService) findNearbyDrivers(ctx context.Context, request rideMatchRequest) ([]nearbyDriver, error) {
	const query = `
SELECT d.id, u.email, d.rating, d.vehicle_attrs, c.latitude, c.longitude,
       ST_Distance(
         ST_MakePoint(c.longitude, c.latitude)::geography,
         ST_MakePoint($1, $2)::geography
       ) / 1000 as distance_km
FROM drivers d
JOIN users u ON d.id = u.id
JOIN coordinates c ON c.entity_id = d.id
  AND c.entity_type = 'driver'
  AND c.is_current = true
WHERE d.status = 'AVAILABLE'
  AND d.vehicle_type = $3
  AND ST_DWithin(
        ST_MakePoint(c.longitude, c.latitude)::geography,
        ST_MakePoint($1, $2)::geography,
        $4
      )
ORDER BY distance_km, d.rating DESC
LIMIT 10;
`

	rows, err := s.db.Query(ctx, query, request.PickupLng, request.PickupLat, request.VehicleType, request.MaxDistanceKm*1000)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	drivers := make([]nearbyDriver, 0)
	for rows.Next() {
		var driverID string
		var email string
		var rating float64
		var vehicleAttrs []byte
		var lat, lng, distance float64
		if err := rows.Scan(&driverID, &email, &rating, &vehicleAttrs, &lat, &lng, &distance); err != nil {
			return nil, err
		}
		parsedID, err := uuid.FromString(driverID)
		if err != nil {
			return nil, err
		}
		var attrs map[string]interface{}
		if len(vehicleAttrs) > 0 {
			_ = json.Unmarshal(vehicleAttrs, &attrs)
		}

		drivers = append(drivers, nearbyDriver{
			ID:          parsedID,
			Email:       email,
			Rating:      rating,
			Latitude:    lat,
			Longitude:   lng,
			DistanceKm:  distance,
			VehicleInfo: parseVehicleInfo(attrs),
		})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return drivers, nil
}

func (s *DriverService) setDriverStatus(ctx context.Context, driverID, status, correlationID string) error {
	_, err := s.updateDriverStatus(ctx, driverID, status, correlationID)
	return err
}

func (s *DriverService) updateDriverStatus(ctx context.Context, driverID, newStatus, correlationID string) (string, error) {
	var oldStatus string
	if err := s.db.QueryRow(ctx, "select status from drivers where id = $1", driverID).Scan(&oldStatus); err != nil {
		if err != pgx.ErrNoRows {
			return "", err
		}
		oldStatus = ""
	}
	if _, err := s.db.Exec(ctx, "update drivers set status = $2, updated_at = now() where id = $1", driverID, newStatus); err != nil {
		return oldStatus, err
	}

	if s.driverPublisher != nil {
		statusMessage := mq.DriverStatusMessage{
			UpdatedAt: time.Now().UTC(),
			DriverID:  driverID,
			OldStatus: oldStatus,
			NewStatus: newStatus,
		}
		if correlationID != "" {
			statusMessage.Metadata = map[string]interface{}{"correlation_id": correlationID}
		}
		if err := s.driverPublisher.PublishDriverStatus(ctx, driverID, statusMessage); err != nil {
			slog.Warn("failed to publish driver status", "error", err)
		}
	}

	return oldStatus, nil
}

func (s *DriverService) enforceLocationRateLimit(driverID string) error {
	parsedID, err := uuid.FromString(driverID)
	if err != nil {
		return err
	}
	from := time.Now().UTC()

	s.locationMu.Lock()
	defer s.locationMu.Unlock()
	if last, ok := s.lastLocationUpdate[parsedID]; ok {
		if from.Sub(last) < locationRateLimit {
			return fmt.Errorf("rate limit exceeded: max 1 update per %s", locationRateLimit)
		}
	}

	s.lastLocationUpdate[parsedID] = from
	return nil
}

func parseRideMatchRequest(body []byte) (rideMatchRequest, error) {
	var payload struct {
		RideID         string `json:"ride_id"`
		RideNumber     string `json:"ride_number"`
		VehicleType    string `json:"vehicle_type"`
		RideType       string `json:"ride_type"`
		PickupLocation *struct {
			Lat     float64 `json:"lat"`
			Lng     float64 `json:"lng"`
			Address string  `json:"address"`
		} `json:"pickup_location"`
		DestinationLocation *struct {
			Lat     float64 `json:"lat"`
			Lng     float64 `json:"lng"`
			Address string  `json:"address"`
		} `json:"destination_location"`
		PickupLat       float64 `json:"pickup_lat"`
		PickupLng       float64 `json:"pickup_lng"`
		PickupAddr      string  `json:"pickup_addr"`
		DestinationLat  float64 `json:"dest_lat"`
		DestinationLng  float64 `json:"dest_lng"`
		DestinationAddr string  `json:"dest_addr"`
		EstimatedFare   float64 `json:"estimated_fare"`
		MaxDistanceKm   float64 `json:"max_distance_km"`
		TimeoutSeconds  int     `json:"timeout_seconds"`
		CorrelationID   string  `json:"correlation_id"`
	}

	if err := json.Unmarshal(body, &payload); err != nil {
		return rideMatchRequest{}, err
	}

	request := rideMatchRequest{
		RideID:         payload.RideID,
		RideNumber:     payload.RideNumber,
		VehicleType:    payload.VehicleType,
		EstimatedFare:  payload.EstimatedFare,
		MaxDistanceKm:  payload.MaxDistanceKm,
		TimeoutSeconds: payload.TimeoutSeconds,
		CorrelationID:  payload.CorrelationID,
	}
	if request.VehicleType == "" {
		request.VehicleType = payload.RideType
	}

	if payload.PickupLocation != nil {
		request.PickupLat = payload.PickupLocation.Lat
		request.PickupLng = payload.PickupLocation.Lng
		request.PickupAddress = payload.PickupLocation.Address
	} else {
		request.PickupLat = payload.PickupLat
		request.PickupLng = payload.PickupLng
		request.PickupAddress = payload.PickupAddr
	}

	if payload.DestinationLocation != nil {
		request.DestinationLat = payload.DestinationLocation.Lat
		request.DestinationLng = payload.DestinationLocation.Lng
		request.DestinationAddress = payload.DestinationLocation.Address
	} else {
		request.DestinationLat = payload.DestinationLat
		request.DestinationLng = payload.DestinationLng
		request.DestinationAddress = payload.DestinationAddr
	}

	if request.RideID == "" || request.VehicleType == "" {
		return rideMatchRequest{}, errors.New("invalid ride match request payload")
	}
	return request, nil
}

func parseRideStatusMessage(body []byte) (string, string, string, error) {
	var payload struct {
		Status        string `json:"status"`
		NewStatus     string `json:"new_status"`
		DriverID      string `json:"driver_id"`
		CorrelationID string `json:"correlation_id"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return "", "", "", err
	}

	status := payload.NewStatus
	if status == "" {
		status = payload.Status
	}

	return status, payload.DriverID, payload.CorrelationID, nil
}

func mapRideStatusToDriverStatus(status string) string {
	switch status {
	case "MATCHED", "IN_PROGRESS":
		return "BUSY"
	case "EN_ROUTE", "ARRIVED":
		return "EN_ROUTE"
	case "COMPLETED", "CANCELLED":
		return "AVAILABLE"
	default:
		return ""
	}
}

func parseVehicleInfo(attrs map[string]interface{}) *mq.VehicleInfo {
	if len(attrs) == 0 {
		return nil
	}

	vehicle := &mq.VehicleInfo{}
	if value, ok := attrs["vehicle_make"].(string); ok {
		vehicle.Make = value
	}
	if value, ok := attrs["vehicle_model"].(string); ok {
		vehicle.Model = value
	}
	if value, ok := attrs["vehicle_color"].(string); ok {
		vehicle.Color = value
	}
	if value, ok := attrs["vehicle_plate"].(string); ok {
		vehicle.Plate = value
	}
	if vehicle.Make == "" && vehicle.Model == "" && vehicle.Color == "" && vehicle.Plate == "" {
		return nil
	}
	return vehicle
}

func estimateArrivalMinutes(distanceKm, speedKmh float64) int {
	if speedKmh <= 0 {
		speedKmh = defaultSpeedKmh
	}
	minutes := (distanceKm / speedKmh) * 60
	return int(math.Ceil(minutes))
}

func estimateRideDurationMinutes(pickupLat, pickupLng, destLat, destLng float64) int {
	distanceKm := geo.Distance(pickupLat, pickupLng, destLat, destLng)
	minutes := distanceKm * 3
	if minutes < 1 {
		minutes = 1
	}
	return int(math.Ceil(minutes))
}
