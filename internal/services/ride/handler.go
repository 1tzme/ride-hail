package ride

import (
	"encoding/json"
	"io"
	"net/http"
	"ride-hail/internal/auth"
	"ride-hail/internal/middleware"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/server"
)

type handler struct {
	service *RideService
	manager *server.Manager
	auth    *auth.AuthService
}

func newHandler(service *RideService, manager *server.Manager, auth *auth.AuthService) *handler {
	return &handler{
		service: service,
		manager: manager,
		auth:    auth,
	}
}

func (h handler) create(w http.ResponseWriter, r *http.Request) {
	var inputCreateRide CreateRideRequest
	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	if err := json.Unmarshal(data, &inputCreateRide); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	// Extract passenger ID from JWT claims in context
	claims, ok := r.Context().Value(middleware.UserContextKey).(auth.JWTClaims)
	if !ok {
		http.Error(w, "unauthorized: invalid user context", http.StatusUnauthorized)
		return
	}

	// Set passenger ID from authenticated user
	inputCreateRide.PassengerID = claims.UserID

	if err := inputCreateRide.Validate(); err != nil {
		http.Error(w, "invalid input: "+err.Error(), http.StatusBadRequest)
		return
	}

	ride, err := h.service.CreateRide(r.Context(), inputCreateRide)

	if err != nil {
		http.Error(w, "failed to create ride: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	bytes, _ := json.Marshal(ride)

	w.Write(bytes)
}

func (h handler) cancel(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
	w.Write([]byte("cancel ride endpoint not implemented"))
}

func (h handler) websocket(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
	w.Write([]byte("ride websocket endpoint not implemented"))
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
