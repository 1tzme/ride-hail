package driver

import (
	"net/http"
	"strings"
)

type handler struct {
	service DriverService
}

func (h handler) driverSubrouter(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/drivers/")
	path = strings.Trim(path, "/")
	if path == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	parts := strings.Split(path, "/")
	if len(parts) != 2 {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	driverID := parts[0]
	action := parts[1]

	switch action {
	case "online":
		h.driverOnline(w, r, driverID)
	case "offline":
		h.driverOffline(w, r, driverID)
	case "location":
		h.updateDriverLocation(w, r, driverID)
	case "start":
		h.startRide(w, r, driverID)
	case "complete":
		h.completeRide(w, r, driverID)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (h handler) driverWsSubrouter(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/ws/drivers/")
	driverID := strings.Trim(path, "/")
	if driverID == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	// No additional subpaths supported.
	if strings.Contains(driverID, "/") {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	h.driverWs(w, r, driverID)
}

func (h handler) driverOnline(w http.ResponseWriter, r *http.Request, driverID string) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if strings.TrimSpace(driverID) == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNotImplemented)
}

func (h handler) driverOffline(w http.ResponseWriter, r *http.Request, driverID string) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if strings.TrimSpace(driverID) == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNotImplemented)
}

func (h handler) updateDriverLocation(w http.ResponseWriter, r *http.Request, driverID string) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if strings.TrimSpace(driverID) == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNotImplemented)
}

func (h handler) startRide(w http.ResponseWriter, r *http.Request, driverID string) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if strings.TrimSpace(driverID) == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNotImplemented)
}

func (h handler) completeRide(w http.ResponseWriter, r *http.Request, driverID string) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if strings.TrimSpace(driverID) == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNotImplemented)
}

func (h handler) driverWs(w http.ResponseWriter, r *http.Request, driverID string) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if strings.TrimSpace(driverID) == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// WebSocket upgrade/handling is intentionally not implemented yet.
	w.WriteHeader(http.StatusNotImplemented)
}
