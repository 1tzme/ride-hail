package api

import (
	"encoding/json"
	"io"
	"net/http"

	"ride-hail/internal/auth"
	"ride-hail/internal/services/ride"
	"ride-hail/internal/services/ride/infrastructure"
	"ride-hail/internal/shared/core"
	"ride-hail/internal/shared/httputil"
	"ride-hail/pkg/uuid"
	"ride-hail/pkg/ws"
)

type handler struct {
	service   *ride.RideService
	wsService infrastructure.WebSocketService
	manager   *ws.Manager // Deprecated: use wsService instead
	auth      *auth.AuthService
}

func newHandler(service *ride.RideService, manager *ws.Manager, auth *auth.AuthService) *handler {
	wsService := infrastructure.NewWebSocketService()
	return &handler{
		service:   service,
		wsService: wsService,
		manager:   manager, // Keep for backward compatibility temporarily
		auth:      auth,
	}
}

func (h handler) create(w http.ResponseWriter, r *http.Request) {
	// Verify user has PASSENGER role
	if err := httputil.RequirePassenger(r); err != nil {
		httputil.WriteForbidden(w, err.Error())
		return
	}

	// Decode and validate request
	var req ride.CreateRideRequest
	if !httputil.DecodeValidateAndRespond(w, r, &req) {
		return
	}

	// Extract passenger ID from JWT claims
	passengerID, err := httputil.GetUserID(r)
	if err != nil {
		httputil.WriteUnauthorized(w, "invalid user context")
		return
	}

	// Set passenger ID from authenticated user
	req.PassengerID = passengerID

	// Create ride
	rideResp, err := h.service.CreateRide(r.Context(), req)
	if err != nil {
		httputil.WriteInternalError(w, "failed to create ride: "+err.Error())
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, rideResp)
}

func (h handler) cancel(w http.ResponseWriter, r *http.Request) {
	// Extract ride ID from URL path
	rideID, err := httputil.GetPathUUID(r, "id")
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid ride ID format")
		return
	}

	// Extract passenger ID from JWT claims
	passengerID, err := httputil.GetUserID(r)
	if err != nil {
		httputil.WriteUnauthorized(w, "invalid user context")
		return
	}

	// Read and validate cancel request
	var cancelReq ride.CancelRideRequest
	if !httputil.DecodeValidateAndRespond(w, r, &cancelReq) {
		return
	}

	// Cancel the ride
	response, err := h.service.CancelRide(r.Context(), rideID, passengerID, cancelReq.Reason)
	if err != nil {
		// Check for specific error types
		switch err.Error() {
		case "ride not found: no rows in result set", "ride not found: sql: no rows in result set":
			httputil.WriteError(w, http.StatusNotFound, "ride not found")
		case "unauthorized: ride does not belong to passenger":
			httputil.WriteForbidden(w, "you can only cancel your own rides")
		case "cannot cancel completed ride", "ride is already cancelled":
			httputil.WriteError(w, http.StatusBadRequest, err.Error())
		default:
			httputil.WriteInternalError(w, "failed to cancel ride: "+err.Error())
		}
		return
	}

	httputil.WriteJSON(w, http.StatusOK, response)
}

func (h handler) websocket(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.FromString(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	h.manager.ServeWS(w, r, id)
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

	token, err := h.auth.SignUp(r.Context(), input, core.UserRolePassenger)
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
