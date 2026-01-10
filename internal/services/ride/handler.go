package ride

import (
	"net/http"
	"strings"
)

type handler struct {
	service RideService
}

func (h handler) createRide(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.WriteHeader(http.StatusNotImplemented)
}

func (h handler) rideSubrouter(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/rides/")
	path = strings.Trim(path, "/")

	if path == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	parts := strings.Split(path, "/")
	if len(parts) == 2 && parts[1] == "cancel" {
		h.cancelRide(w, r, parts[0])
		return
	}

	w.WriteHeader(http.StatusNotFound)
}

func (h handler) cancelRide(w http.ResponseWriter, r *http.Request, rideID string) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if strings.TrimSpace(rideID) == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusNotImplemented)
}

func (h handler) passengerWsSubrouter(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/ws/passengers/")
	passengerID := strings.Trim(path, "/")
	if passengerID == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	h.passengerWs(w, r, passengerID)
}

func (h handler) passengerWs(w http.ResponseWriter, r *http.Request, passengerID string) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if strings.TrimSpace(passengerID) == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// WebSocket upgrade/handling is intentionally not implemented yet.
	w.WriteHeader(http.StatusNotImplemented)
}
