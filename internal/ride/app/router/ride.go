package router

import (
	"net/http"
	sqlc "ride-hail/internal/pkg/db"
	"ride-hail/internal/pkg/server"
	"ride-hail/pkg/mq"
)

// NewRouter creates a new HTTP router for the Ride Service
func NewRouter(_queries *sqlc.Queries, _mqClient *mq.Client, _wsManager *server.Manager) http.Handler {
	mux := http.NewServeMux()
	
	// Health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	
	// Ride endpoints (to be implemented in Phase 3)
	mux.HandleFunc("/rides", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Ride endpoint"))
	})
	
	return mux
}

