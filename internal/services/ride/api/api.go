package ride_api

import (
	"context"
	"net/http"

	"ride-hail/internal/auth"
	"ride-hail/internal/middleware"
	"ride-hail/internal/services/ride"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/ws"
)

type RideApi struct {
	websocketManager *ws.Manager
	authMiddleware   middleware.Middleware
	handler          *handler
	server           *http.Server
}

func NewRideApi(ctx context.Context,authService *auth.AuthService, ride *ride.RideService, port string) *RideApi {
	wsManager := ws.NewManager(ctx)

	authMiddleware := middleware.AuthMiddleware(*authService, core.UserRolePassenger)
	handler := newHandler(ride, wsManager, authService)

	api := &RideApi{
		websocketManager: wsManager,
		authMiddleware:   authMiddleware,
		handler:          handler,
		server: &http.Server{
			Addr: ":" + port,
		},
	}
	return api
}

func (r *RideApi) Start() error {
	mux := http.NewServeMux()

	chain := middleware.CreateMiddlewareChain(middleware.LoggingMiddleware, r.authMiddleware)

	mux.Handle("POST /sign_up", middleware.LoggingMiddleware(r.handler.signUp))
	mux.Handle("POST /login", middleware.LoggingMiddleware(r.handler.login))

	mux.Handle("POST /rides", chain(r.handler.create))

	mux.Handle("POST /rides/{id}/cancel", chain(r.handler.cancel))

	mux.Handle("GET /ws/passengers/{id}", middleware.LoggingMiddleware(r.handler.websocket))

	r.server.Handler = mux

	return r.server.ListenAndServe()
}

func (r *RideApi) StopServer(ctx context.Context) error {
	return r.server.Shutdown(ctx)
}

func (r *RideApi) GetWebsocketManager() *ws.Manager {
	return r.websocketManager
}
