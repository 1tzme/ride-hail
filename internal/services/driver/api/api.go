package api

import (
	"context"
	"net/http"

	"ride-hail/internal/auth"
	"ride-hail/internal/services/driver"
	"ride-hail/internal/shared/api"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/ws"
)

type DriverApi struct {
	*api.BaseAPI
	handler *handler
}

func NewDriverApi(authService *auth.AuthService, driverService *driver.DriverService, port string) *DriverApi {
	base := api.NewBaseAPI(authService, port, core.UserRoleDriver, true)
	handler := newHandler(driverService, authService, base.WebsocketManager)

	return &DriverApi{
		BaseAPI: base,
		handler: handler,
	}
}

func (d *DriverApi) Start() error {
	mux := http.NewServeMux()

	chain := d.AuthChain()
	logging := d.LoggingOnly()

	mux.Handle("POST /sign_up", logging(d.handler.signUp))
	mux.Handle("POST /login", logging(d.handler.login))
	mux.Handle("POST /drivers/{driver_id}/online", chain(d.handler.online))
	mux.Handle("POST /drivers/{driver_id}/offline", chain(d.handler.offline))
	mux.Handle("POST /drivers/{driver_id}/location", chain(d.handler.location))
	mux.Handle("POST /drivers/{driver_id}/start", chain(d.handler.start))
	mux.Handle("POST /drivers/{driver_id}/complete", chain(d.handler.complete))
	mux.Handle("GET /ws/drivers/{id}", logging(d.handler.websocket))

	d.Server.Handler = mux
	return d.BaseAPI.Start()
}

func (d *DriverApi) StopServer(ctx context.Context) error {
	return d.BaseAPI.Stop(ctx)
}

func (d *DriverApi) GetWebsocketManager() *ws.Manager {
	return d.WebsocketManager
}
