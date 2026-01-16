package driver

import (
	"encoding/json"
	"io"
	"net/http"
	"ride-hail/internal/auth"
	"ride-hail/internal/middleware"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/server"
	"ride-hail/pkg/uuid"
)

type handler struct {
	service   *DriverService
	auth      *auth.AuthService
	wsManager *server.Manager
}

func newHandler(service *DriverService, authService *auth.AuthService, wsManager *server.Manager) *handler {
	return &handler{
		service:   service,
		auth:      authService,
		wsManager: wsManager,
	}
}

func (h handler) signUp(w http.ResponseWriter, r *http.Request) {
	var input auth.RegisterInput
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

	token, err := h.auth.SignUp(r.Context(), input, core.UserRoleDriver)
	if err != nil {
		http.Error(w, "failed to register user: "+err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(token))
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
	w.Write([]byte(token))
}

func (h *handler) online(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(middleware.UserContextKey).(auth.JWTClaims)
	if !ok {
		http.Error(w, "unauthorized: invalid user context", http.StatusUnauthorized)
		return
	}

	driverID := r.PathValue("driver_id")
	if driverID == "" {
		http.Error(w, "driver_id is required", http.StatusBadRequest)
		return
	}
	if claims.UserID.String() != driverID {
		http.Error(w, "forbidden: cannot update other driver", http.StatusForbidden)
		return
	}
	if err := uuid.Validate(driverID); err != nil {
		http.Error(w, "invalid driver_id", http.StatusBadRequest)
		return
	}

	var input OnlineRequest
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
	if err := input.Validate(); err != nil {
		http.Error(w, "invalid input: "+err.Error(), http.StatusBadRequest)
		return
	}

	output, err := h.service.GoOnline(r.Context(), OnlineInput{
		DriverID:  driverID,
		Latitude:  input.Latitude,
		Longitude: input.Longitude,
	})
	if err != nil {
		http.Error(w, "failed to set online: "+err.Error(), http.StatusInternalServerError)
		return
	}

	resp := OnlineResponse{
		Status:    output.Status,
		SessionID: output.SessionID,
		Message:   "driver is online",
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *handler) offline(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(middleware.UserContextKey).(auth.JWTClaims)
	if !ok {
		http.Error(w, "unauthorized: invalid user context", http.StatusUnauthorized)
		return
	}

	driverID := r.PathValue("driver_id")
	if driverID == "" {
		http.Error(w, "driver_id is required", http.StatusBadRequest)
		return
	}
	if claims.UserID.String() != driverID {
		http.Error(w, "forbidden: cannot update other driver", http.StatusForbidden)
		return
	}
	if err := uuid.Validate(driverID); err != nil {
		http.Error(w, "invalid driver_id", http.StatusBadRequest)
		return
	}

	output, err := h.service.GoOffline(r.Context(), driverID)
	if err != nil {
		http.Error(w, "failed to set offline: "+err.Error(), http.StatusInternalServerError)
		return
	}

	resp := OfflineResponse{
		Status:    "OFFLINE",
		SessionID: output.SessionID,
		SessionSummary: &SessionSummary{
			DurationHours:  output.DurationHours,
			RidesCompleted: output.RidesCompleted,
			Earnings:       output.Earnings,
		},
		Message: "driver is offline",
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *handler) location(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(middleware.UserContextKey).(auth.JWTClaims)
	if !ok {
		http.Error(w, "unauthorized: invalid user context", http.StatusUnauthorized)
		return
	}

	driverID := r.PathValue("driver_id")
	if driverID == "" {
		http.Error(w, "driver_id is required", http.StatusBadRequest)
		return
	}
	if claims.UserID.String() != driverID {
		http.Error(w, "forbidden: cannot update other driver", http.StatusForbidden)
		return
	}
	if err := uuid.Validate(driverID); err != nil {
		http.Error(w, "invalid driver_id", http.StatusBadRequest)
		return
	}

	var input LocationUpdateRequest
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
	if err := input.Validate(); err != nil {
		http.Error(w, "invalid input: "+err.Error(), http.StatusBadRequest)
		return
	}

	output, err := h.service.UpdateLocation(r.Context(), LocationUpdateInput{
		DriverID:       driverID,
		Latitude:       input.Latitude,
		Longitude:      input.Longitude,
		AccuracyMeters: input.AccuracyMeters,
		SpeedKmh:       input.SpeedKmh,
		HeadingDegrees: input.HeadingDegrees,
	})
	if err != nil {
		http.Error(w, "failed to update location: "+err.Error(), http.StatusBadRequest)
		return
	}

	resp := LocationUpdateResponse{
		CoordinateID: output.CoordinateID,
		UpdatedAt:    output.UpdatedAt,
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *handler) start(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(middleware.UserContextKey).(auth.JWTClaims)
	if !ok {
		http.Error(w, "unauthorized: invalid user context", http.StatusUnauthorized)
		return
	}

	driverID := r.PathValue("driver_id")
	if driverID == "" {
		http.Error(w, "driver_id is required", http.StatusBadRequest)
		return
	}
	if claims.UserID.String() != driverID {
		http.Error(w, "forbidden: cannot update other driver", http.StatusForbidden)
		return
	}
	if err := uuid.Validate(driverID); err != nil {
		http.Error(w, "invalid driver_id", http.StatusBadRequest)
		return
	}

	var input StartRideRequest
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
	if err := input.Validate(); err != nil {
		http.Error(w, "invalid input: "+err.Error(), http.StatusBadRequest)
		return
	}

	output, err := h.service.StartRide(r.Context(), StartRideInput{
		DriverID:  driverID,
		RideID:    input.RideID,
		Latitude:  input.Latitude,
		Longitude: input.Longitude,
	})
	if err != nil {
		http.Error(w, "failed to start ride: "+err.Error(), http.StatusInternalServerError)
		return
	}

	resp := StartRideResponse{
		RideID:    output.RideID,
		Status:    output.Status,
		StartedAt: output.StartedAt,
		Message:   "ride started",
	}
	writeJSON(w, http.StatusOK, resp)
}
func (h *handler) complete(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(middleware.UserContextKey).(auth.JWTClaims)
	if !ok {
		http.Error(w, "unauthorized: invalid user context", http.StatusUnauthorized)
		return
	}

	driverID := r.PathValue("driver_id")
	if driverID == "" {
		http.Error(w, "driver_id is required", http.StatusBadRequest)
		return
	}
	if claims.UserID.String() != driverID {
		http.Error(w, "forbidden: cannot update other driver", http.StatusForbidden)
		return
	}
	if err := uuid.Validate(driverID); err != nil {
		http.Error(w, "invalid driver_id", http.StatusBadRequest)
		return
	}

	var input CompleteRideRequest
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
	if err := input.Validate(); err != nil {
		http.Error(w, "invalid input: "+err.Error(), http.StatusBadRequest)
		return
	}

	output, err := h.service.CompleteRide(r.Context(), CompleteRideInput{
		DriverID:              driverID,
		RideID:                input.RideID,
		FinalLatitude:         input.FinalLatitude,
		FinalLongitude:        input.FinalLongitude,
		ActualDistanceKm:      input.ActualDistanceKm,
		ActualDurationMinutes: input.ActualDurationMinutes,
	})
	if err != nil {
		http.Error(w, "failed to complete ride: "+err.Error(), http.StatusInternalServerError)
		return
	}

	resp := CompleteRideResponse{
		RideID:         output.RideID,
		Status:         output.Status,
		CompletedAt:    output.CompletedAt,
		DriverEarnings: output.DriverEarnings,
		Message:        "ride completed",
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *handler) websocket(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(middleware.UserContextKey).(auth.JWTClaims)
	if !ok {
		http.Error(w, "unauthorized: invalid user context", http.StatusUnauthorized)
		return
	}

	driverID := r.PathValue("id")
	if driverID == "" {
		http.Error(w, "driver_id is required", http.StatusBadRequest)
		return
	}
	if claims.UserID.String() != driverID {
		http.Error(w, "forbidden: cannot open websocket for another driver", http.StatusForbidden)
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
