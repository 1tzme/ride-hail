package api

import (
	"net/http"
	"time"

	"ride-hail/internal/auth"
	"ride-hail/internal/services/driver"
	"ride-hail/internal/services/driver/domain"
	"ride-hail/internal/services/driver/infrastructure"
	"ride-hail/internal/shared/core"
	appErrors "ride-hail/internal/shared/errors"
	"ride-hail/internal/shared/httputil"
	"ride-hail/pkg/uuid"
	"ride-hail/pkg/ws"
)

type handler struct {
	service   *driver.DriverService
	auth      *auth.AuthService
	wsService infrastructure.WebSocketService
	wsManager *ws.Manager // Deprecated: use wsService instead
}

func newHandler(service *driver.DriverService, authService *auth.AuthService, wsManager *ws.Manager) *handler {
	wsService := infrastructure.NewWebSocketService()
	return &handler{
		service:   service,
		auth:      authService,
		wsService: wsService,
		wsManager: wsManager, // Keep for backward compatibility temporarily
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
	if err := httputil.DecodeJSONBody(r, &input); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}

	if input.Email == "" || input.Password == "" {
		httputil.WriteError(w, http.StatusBadRequest, "email and password are required")
		return
	}
	if input.LicenseNumber == "" {
		httputil.WriteError(w, http.StatusBadRequest, "license_number is required")
		return
	}
	if input.VehicleType == "" {
		httputil.WriteError(w, http.StatusBadRequest, "vehicle_type is required (ECONOMY, PREMIUM, XL)")
		return
	}

	validTypes := map[string]bool{"ECONOMY": true, "PREMIUM": true, "XL": true}
	if !validTypes[input.VehicleType] {
		httputil.WriteError(w, http.StatusBadRequest, "invalid vehicle_type: must be ECONOMY, PREMIUM, or XL")
		return
	}

	authInput := auth.RegisterInput{
		Email:    input.Email,
		Password: input.Password,
		Attrs:    make(map[string]string),
	}

	token, err := h.auth.SignUp(r.Context(), authInput, core.UserRoleDriver)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "failed to register driver: "+err.Error())
		return
	}

	claims, err := h.auth.ParseToken(token)
	if err != nil {
		httputil.WriteInternalError(w, "failed to parse token: "+err.Error())
		return
	}
	userID := claims.UserID

	if err := h.service.RegisterDriver(r.Context(), userID, input.LicenseNumber, input.VehicleType, input.VehicleAttrs); err != nil {
		httputil.WriteInternalError(w, "failed to create driver record: "+err.Error())
		return
	}

	response := map[string]interface{}{
		"token":   token,
		"message": "Driver registered successfully",
	}

	httputil.WriteJSON(w, http.StatusCreated, response)
}

func (h handler) login(w http.ResponseWriter, r *http.Request) {
	var input auth.LoginInput
	if err := httputil.DecodeJSONBody(r, &input); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}

	token, err := h.auth.LogIn(r.Context(), input)
	if err != nil {
		httputil.WriteUnauthorized(w, "failed to login: "+err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(token))
}

func (h *handler) online(w http.ResponseWriter, r *http.Request) {
	userID, err := httputil.GetUserID(r)
	if err != nil {
		httputil.WriteUnauthorized(w, "invalid user context")
		return
	}

	driverID, err := httputil.GetPathUUID(r, "driver_id")
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid driver_id")
		return
	}

	if userID != driverID {
		httputil.WriteForbidden(w, "cannot access another driver")
		return
	}

	var input domain.OnlineRequest
	if !httputil.DecodeValidateAndRespond(w, r, &input) {
		return
	}

	input.DriverID = driverID

	sessionID, err := h.service.Online(r.Context(), input)
	if err != nil {
		httputil.WriteError(w, appErrors.GetStatusCode(err), err.Error())
		return
	}

	httputil.WriteJSON(w, http.StatusOK, domain.OnlineResponse{
		Status:    core.DriverStatusAvailable.String(),
		SessionID: sessionID,
		Message:   "You are now online and ready to accept rides",
	})
}

func (h *handler) offline(w http.ResponseWriter, r *http.Request) {
	userID, err := httputil.GetUserID(r)
	if err != nil {
		httputil.WriteUnauthorized(w, "invalid user context")
		return
	}

	driverID, err := httputil.GetPathUUID(r, "driver_id")
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid driver_id")
		return
	}

	if userID != driverID {
		httputil.WriteForbidden(w, "cannot access another driver")
		return
	}

	response, err := h.service.Offline(r.Context(), driverID)
	if err != nil {
		httputil.WriteError(w, appErrors.GetStatusCode(err), err.Error())
		return
	}

	httputil.WriteJSON(w, http.StatusOK, response)
}

func (h *handler) location(w http.ResponseWriter, r *http.Request) {
	userID, err := httputil.GetUserID(r)
	if err != nil {
		httputil.WriteUnauthorized(w, "invalid user context")
		return
	}

	driverID, err := httputil.GetPathUUID(r, "driver_id")
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid driver_id")
		return
	}

	if userID != driverID {
		httputil.WriteForbidden(w, "cannot access another driver")
		return
	}

	var input domain.LocationUpdateRequest
	if !httputil.DecodeValidateAndRespond(w, r, &input) {
		return
	}

	input.DriverID = driverID
	id, err := h.service.Location(r.Context(), input)
	if err != nil {
		httputil.WriteError(w, appErrors.GetStatusCode(err), err.Error())
		return
	}

	httputil.WriteJSON(w, http.StatusOK, domain.LocationUpdateResponse{
		CoordinateID: id.String(),
		UpdatedAt:    time.Now().UTC(),
	})
}

func (h *handler) start(w http.ResponseWriter, r *http.Request) {
	userID, err := httputil.GetUserID(r)
	if err != nil {
		httputil.WriteUnauthorized(w, "invalid user context")
		return
	}

	driverID, err := httputil.GetPathUUID(r, "driver_id")
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid driver_id")
		return
	}

	if userID != driverID {
		httputil.WriteForbidden(w, "cannot access another driver")
		return
	}

	var input domain.StartRideRequest
	if !httputil.DecodeValidateAndRespond(w, r, &input) {
		return
	}

	input.DriverID = driverID

	if err := h.service.StartRide(r.Context(), input); err != nil {
		httputil.WriteError(w, appErrors.GetStatusCode(err), err.Error())
		return
	}

	rideID, _ := uuid.FromString(input.RideID)
	httputil.WriteJSON(w, http.StatusOK, domain.StartRideResponse{
		RideID:    rideID.String(),
		Status:    core.DriverStatusBusy.String(),
		StartedAt: time.Now().UTC(),
		Message:   "Ride started successfully",
	})
}

func (h *handler) complete(w http.ResponseWriter, r *http.Request) {
	userID, err := httputil.GetUserID(r)
	if err != nil {
		httputil.WriteUnauthorized(w, "invalid user context")
		return
	}

	driverID, err := httputil.GetPathUUID(r, "driver_id")
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid driver_id")
		return
	}

	if userID != driverID {
		httputil.WriteForbidden(w, "cannot access another driver")
		return
	}

	var input domain.CompleteRideRequest
	if !httputil.DecodeValidateAndRespond(w, r, &input) {
		return
	}

	input.DriverID = driverID

	if err := h.service.Complete(r.Context(), input); err != nil {
		httputil.WriteError(w, appErrors.GetStatusCode(err), err.Error())
		return
	}

	httputil.WriteJSON(w, http.StatusOK, domain.CompleteRideResponse{
		RideID:      input.RideID.String(),
		Status:      core.DriverStatusAvailable.String(),
		CompletedAt: time.Now().UTC(),
		Message:     "Ride completed successfully",
	})
}

func (h *handler) websocket(w http.ResponseWriter, r *http.Request) {
	id, err := httputil.GetPathUUID(r, "id")
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}

	h.wsManager.ServeWS(w, r, id)
}
