package ride

import (
	"net/http"
	"ride-hail/internal/middleware"
	"ride-hail/pkg/server"
)

type RideApi struct {
	websocket      server.Manager
	logMiddleware  middleware.Middleware
	authMiddleware middleware.Middleware
	handler        handler
}

func (r *RideApi) Serve() http.Handler {
	mux := http.NewServeMux()

	var mws []middleware.Middleware
	if r.logMiddleware != nil {
		mws = append(mws, r.logMiddleware)
	}
	if r.authMiddleware != nil {
		mws = append(mws, r.authMiddleware)
	}
	chain := middleware.CreateMiddlewareChain(mws...)

	mux.Handle("POST /rides", chain(http.HandlerFunc(r.handler.createRide)))

	mux.Handle("POST /rides/", chain(http.HandlerFunc(r.handler.rideSubrouter)))

	// Passenger WebSocket endpoint
	mux.Handle("GET /ws/passengers/", chain(http.HandlerFunc(r.handler.passengerWsSubrouter)))

	return mux
}
