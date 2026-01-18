package ride

import (
	"context"
	"net/http"

	"ride-hail/internal/auth"
	"ride-hail/internal/shared/api"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/ws"
)

type RideApi struct {
	*api.BaseAPI
	handler *handler
}

func NewRideApi(authService *auth.AuthService, ride *RideService, port string) *RideApi {
	base := api.NewBaseAPI(authService, port, core.UserRolePassenger, true)
	handler := newHandler(ride, base.WebsocketManager, authService)

	return &RideApi{
		BaseAPI: base,
		handler: handler,
	}
}

func (r *RideApi) Start() error {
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

func (r *RideApi) StopServer(ctx context.Context) error {
	return r.BaseAPI.Stop(ctx)
}

func (r *RideApi) GetWebsocketManager() *ws.Manager {
	return r.WebsocketManager
}
