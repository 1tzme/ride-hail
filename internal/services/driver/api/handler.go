package api

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"ride-hail/internal/auth"
	"ride-hail/internal/middleware"
	"ride-hail/internal/services/driver"
	"ride-hail/internal/services/driver/domain"
	"ride-hail/internal/shared/core"
	appErrors "ride-hail/internal/shared/errors"
	"ride-hail/pkg/uuid"
	"ride-hail/pkg/ws"
)

type handler struct {
	service   *driver.DriverService
	auth      *auth.AuthService
	wsManager *ws.Manager
}

func newHandler(service *driver.DriverService, authService *auth.AuthService, wsManager *ws.Manager) *handler {
	return &handler{
		service:   service,
		auth:      authService,
		wsManager: wsManager,
	}
}

type DriverRegisterInput struct {
	Email         string                 `json:"email"`
	Password      string                 `json:"password"`
	LicenseNumber string                 `json:"license_number"`
	VehicleType   string                 `json:"vehicle_type"`
	VehicleAttrs  map[string]interface{} `json:"vehicle_attrs"`
}

func (h handler) signUp(w http.ResponseWriter, r *http.Request) {
	var input DriverRegisterInput
	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	if err := json.Unmarshal(data, &input); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if input.Email == "" || input.Password == "" {
		http.Error(w, "email and password are required", http.StatusBadRequest)
		return
	}
	if input.LicenseNumber == "" {
		http.Error(w, "license_number is required", http.StatusBadRequest)
		return
	}
	if input.VehicleType == "" {
		http.Error(w, "vehicle_type is required (ECONOMY, PREMIUM, XL)", http.StatusBadRequest)
		return
	}

	validTypes := map[string]bool{"ECONOMY": true, "PREMIUM": true, "XL": true}
	if !validTypes[input.VehicleType] {
		http.Error(w, "invalid vehicle_type: must be ECONOMY, PREMIUM, or XL", http.StatusBadRequest)
		return
	}

	authInput := auth.RegisterInput{
		Email:    input.Email,
		Password: input.Password,
		Attrs:    make(map[string]string),
	}

	token, err := h.auth.SignUp(r.Context(), authInput, core.UserRoleDriver)
	if err != nil {
		http.Error(w, "failed to register driver: "+err.Error(), http.StatusBadRequest)
		return
	}

	claims, err := h.auth.ParseToken(token)
	if err != nil {
		http.Error(w, "failed to parse token: "+err.Error(), http.StatusInternalServerError)
		return
	}
	userID := claims.UserID

	if err := h.service.RegisterDriver(r.Context(), domain.RegisterDriverInput{
		UserID:        userID,
		LicenseNumber: input.LicenseNumber,
		VehicleType:   input.VehicleType,
		VehicleAttrs:  input.VehicleAttrs,
	}); err != nil {
		http.Error(w, "failed to create driver record: "+err.Error(), http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"token":   token,
		"message": "Driver registered successfully",
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (h handler) login(w http.ResponseWriter, r *http.Request) {
	var input auth.LoginInput

	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	if err := json.Unmarshal(data, &input); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	token, err := h.auth.LogIn(r.Context(), input)
	if err != nil {
		http.Error(w, "failed to login: "+err.Error(), http.StatusUnauthorized)
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(token))
}

func (h *handler) online(w http.ResponseWriter, r *http.Request) {
	claims, err := middleware.GetClaimsFromContext(r.Context())
	if err != nil {
		http.Error(w, "unauthorized: invalid user context", http.StatusUnauthorized)
		return
	}

	driverIDStr := r.PathValue("driver_id")
	if driverIDStr == "" {
		http.Error(w, "driver_id is required", http.StatusBadRequest)
		return
	}
	if claims.UserID.String() != driverIDStr {
		http.Error(w, "forbidden: cannot access another driver", http.StatusForbidden)
		return
	}

	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var input domain.OnlineRequest
	if err := json.Unmarshal(data, &input); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if err := input.Validate(); err != nil {
		http.Error(w, "validation error: "+err.Error(), http.StatusBadRequest)
		return
	}

	driverID, err := uuid.FromString(driverIDStr)
	if err != nil {
		http.Error(w, "invalid driver_id", http.StatusBadRequest)
		return
	}
	input.DriverID = driverID

	sessionID, err := h.service.Online(r.Context(), input)
	if err != nil {
		http.Error(w, err.Error(), appErrors.GetStatusCode(err))
		return
	}

	writeJSON(w, http.StatusOK, domain.OnlineResponse{
		Status:    core.DriverStatusAvailable.String(),
		SessionID: sessionID,
		Message:   "You are now online and ready to accept rides",
	})
}

func (h *handler) offline(w http.ResponseWriter, r *http.Request) {
	claims, err := middleware.GetClaimsFromContext(r.Context())
	if err != nil {
		http.Error(w, "unauthorized: invalid user context", http.StatusUnauthorized)
		return
	}

	driverIDStr := r.PathValue("driver_id")
	if driverIDStr == "" {
		http.Error(w, "driver_id is required", http.StatusBadRequest)
		return
	}
	if claims.UserID.String() != driverIDStr {
		http.Error(w, "forbidden: cannot access another driver", http.StatusForbidden)
		return
	}

	driverID, err := uuid.FromString(driverIDStr)
	if err != nil {
		http.Error(w, "invalid driver_id", http.StatusBadRequest)
		return
	}

	if err := h.service.Offline(r.Context(), driverID); err != nil {
		http.Error(w, err.Error(), appErrors.GetStatusCode(err))
		return
	}

	writeJSON(w, http.StatusOK, domain.OfflineResponse{
		Status:    core.DriverStatusOffline.String(),
		SessionID: uuid.Nil,
		Message:   "You are now offline",
	})
}

func (h *handler) location(w http.ResponseWriter, r *http.Request) {
	claims, err := middleware.GetClaimsFromContext(r.Context())
	if err != nil {
		http.Error(w, "unauthorized: invalid user context", http.StatusUnauthorized)
		return
	}

	driverIDStr := r.PathValue("driver_id")
	if driverIDStr == "" {
		http.Error(w, "driver_id is required", http.StatusBadRequest)
		return
	}
	if claims.UserID.String() != driverIDStr {
		http.Error(w, "forbidden: cannot access another driver", http.StatusForbidden)
		return
	}

	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var input domain.LocationUpdateRequest
	if err := json.Unmarshal(data, &input); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if err := input.Validate(); err != nil {
		http.Error(w, "validation error: "+err.Error(), http.StatusBadRequest)
		return
	}

	driverID, err := uuid.FromString(driverIDStr)
	if err != nil {
		http.Error(w, "invalid driver_id", http.StatusBadRequest)
		return
	}
	input.DriverID = driverID

	if err := h.service.Location(r.Context(), input); err != nil {
		http.Error(w, err.Error(), appErrors.GetStatusCode(err))
		return
	}

	writeJSON(w, http.StatusOK, domain.LocationUpdateResponse{
		CoordinateID: uuid.Nil,
		UpdatedAt:    time.Now().UTC(),
	})
}

func (h *handler) start(w http.ResponseWriter, r *http.Request) {
	claims, err := middleware.GetClaimsFromContext(r.Context())
	if err != nil {
		http.Error(w, "unauthorized: invalid user context", http.StatusUnauthorized)
		return
	}

	driverIDStr := r.PathValue("driver_id")
	if driverIDStr == "" {
		http.Error(w, "driver_id is required", http.StatusBadRequest)
		return
	}
	if claims.UserID.String() != driverIDStr {
		http.Error(w, "forbidden: cannot access another driver", http.StatusForbidden)
		return
	}

	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var input domain.StartRideRequest
	if err := json.Unmarshal(data, &input); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if err := input.Validate(); err != nil {
		http.Error(w, "validation error: "+err.Error(), http.StatusBadRequest)
		return
	}

	driverID, err := uuid.FromString(driverIDStr)
	if err != nil {
		http.Error(w, "invalid driver_id", http.StatusBadRequest)
		return
	}

	if err := h.service.StartRide(r.Context(), domain.StartRideInput{
		DriverID:  driverID,
		RideID:    input.RideID,
		Latitude:  input.Latitude,
		Longitude: input.Longitude,
	}); err != nil {
		http.Error(w, err.Error(), appErrors.GetStatusCode(err))
		return
	}

	writeJSON(w, http.StatusOK, domain.StartRideResponse{
		RideID:    input.RideID,
		Status:    core.DriverStatusBusy.String(),
		StartedAt: time.Now().UTC(),
		Message:   "Ride started successfully",
	})
}

func (h *handler) complete(w http.ResponseWriter, r *http.Request) {
	claims, err := middleware.GetClaimsFromContext(r.Context())
	if err != nil {
		http.Error(w, "unauthorized: invalid user context", http.StatusUnauthorized)
		return
	}

	driverIDStr := r.PathValue("driver_id")
	if driverIDStr == "" {
		http.Error(w, "driver_id is required", http.StatusBadRequest)
		return
	}
	if claims.UserID.String() != driverIDStr {
		http.Error(w, "forbidden: cannot access another driver", http.StatusForbidden)
		return
	}

	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var input domain.CompleteRideRequest
	if err := json.Unmarshal(data, &input); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if err := input.Validate(); err != nil {
		http.Error(w, "validation error: "+err.Error(), http.StatusBadRequest)
		return
	}

	driverID, err := uuid.FromString(driverIDStr)
	if err != nil {
		http.Error(w, "invalid driver_id", http.StatusBadRequest)
		return
	}

	if err := h.service.Complete(r.Context(), domain.CompleteRideInput{
		DriverID:              driverID,
		RideID:                input.RideID,
		FinalLatitude:         input.FinalLatitude,
		FinalLongitude:        input.FinalLongitude,
		ActualDistanceKm:      input.ActualDistanceKm,
		ActualDurationMinutes: input.ActualDurationMinutes,
	}); err != nil {
		http.Error(w, err.Error(), appErrors.GetStatusCode(err))
		return
	}

	writeJSON(w, http.StatusOK, domain.CompleteRideResponse{
		RideID:      input.RideID,
		Status:      core.DriverStatusAvailable.String(),
		CompletedAt: time.Now().UTC(),
		Message:     "Ride completed successfully",
	})
}

func (h *handler) websocket(w http.ResponseWriter, r *http.Request) {
	claims, err := middleware.GetClaimsFromContext(r.Context())
	if err != nil {
		http.Error(w, "unauthorized: invalid user context", http.StatusUnauthorized)
		return
	}

	driverIDStr := r.PathValue("driver_id")
	if driverIDStr == "" {
		http.Error(w, "driver_id is required", http.StatusBadRequest)
		return
	}
	if claims.UserID.String() != driverIDStr {
		http.Error(w, "forbidden: cannot access another driver", http.StatusForbidden)
		return
	}

	h.wsManager.ServeWS(w, r)
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	bytes, _ := json.Marshal(payload)
	_, _ = w.Write(bytes)
}
