package api

import (
	"context"
	"net/http"

	"ride-hail/internal/auth"
	"ride-hail/internal/services/ride"
	"ride-hail/internal/shared/api"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/ws"
)

type RideAPI struct {
	*api.BaseAPI
	handler *handler
}

func NewRideAPI(authService *auth.AuthService, rideSvc *ride.RideService, port string) *RideAPI {
	base := api.NewBaseAPI(authService, port, core.UserRolePassenger, true)
	handler := newHandler(rideSvc, base.WebsocketManager, authService)

	return &RideAPI{
		BaseAPI: base,
		handler: handler,
	}
}

func (r *RideAPI) Start() error {
	mux := http.NewServeMux()

	chain := r.AuthChain()
	logging := r.LoggingOnly()

	mux.Handle("POST /sign_up", logging(r.handler.signUp))
	mux.Handle("POST /login", logging(r.handler.login))
	mux.Handle("POST /rides", chain(r.handler.create))
	mux.Handle("POST /rides/{id}/cancel", chain(r.handler.cancel))
	mux.Handle("GET /ws/passengers/{id}", logging(r.handler.websocket))

	r.Server.Handler = mux
	return r.BaseAPI.Start()
}

func (r *RideAPI) StopServer(ctx context.Context) error {
	return r.BaseAPI.Stop(ctx)
}

func (r *RideAPI) GetWebsocketManager() *ws.Manager {
	return r.WebsocketManager
}
