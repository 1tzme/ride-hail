package admin

import (
	"net/http"
	"ride-hail/internal/middleware"
)

type AdminApi struct {
	logMiddleware  middleware.Middleware
	authMiddleware middleware.Middleware
	handler        handler
}

func (a *AdminApi) Serve() http.Handler {
	mux := http.NewServeMux()

	var mws []middleware.Middleware
	if a.logMiddleware != nil {
		mws = append(mws, a.logMiddleware)
	}
	if a.authMiddleware != nil {
		mws = append(mws, a.authMiddleware)
	}
	chain := middleware.CreateMiddlewareChain(mws...)

	mux.Handle("GET /admin/overview", chain(http.HandlerFunc(a.handler.getOverview)))
	mux.Handle("GET /admin/rides/active", chain(http.HandlerFunc(a.handler.getActiveRides)))

	return mux
}
