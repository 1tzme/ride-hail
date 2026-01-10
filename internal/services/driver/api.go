package driver

import (
	"net/http"
	"ride-hail/internal/middleware"
)

type DriverApi struct {
	logMiddleware  middleware.Middleware
	authMiddleware middleware.Middleware
	handler        handler
}

func (d *DriverApi) Serve() http.Handler {
	mux := http.NewServeMux()

	var mws []middleware.Middleware
	if d.logMiddleware != nil {
		mws = append(mws, d.logMiddleware)
	}
	if d.authMiddleware != nil {
		mws = append(mws, d.authMiddleware)
	}
	chain := middleware.CreateMiddlewareChain(mws...)

	// Driver actions
	mux.Handle("POST /drivers/", chain(http.HandlerFunc(d.handler.driverSubrouter)))

	// Driver WebSocket endpoint
	mux.Handle("GET /ws/drivers/", chain(http.HandlerFunc(d.handler.driverWsSubrouter)))

	return mux
}
