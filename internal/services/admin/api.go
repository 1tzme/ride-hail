package admin

import (
	"context"
	"net/http"

	"ride-hail/internal/auth"
	"ride-hail/internal/shared/api"
	"ride-hail/internal/shared/core"
)

type AdminApi struct {
	*api.BaseAPI
	handler handler
}

func NewAdminApi(authService *auth.AuthService, adminService *AdminService, port string) *AdminApi {
	base := api.NewBaseAPI(authService, port, core.UserRoleAdmin, false)
	handler := newHandler(*adminService, authService)

	return &AdminApi{
		BaseAPI: base,
		handler: *handler,
	}
}

func (a *AdminApi) Start() error {
	mux := http.NewServeMux()

	chain := a.AuthChain()
	logging := a.LoggingOnly()

	mux.Handle("POST /sign_up", logging(a.handler.signUp))
	mux.Handle("POST /login", logging(a.handler.login))
	mux.Handle("GET /admin/overview", chain(a.handler.overview))
	mux.Handle("GET /admin/rides/active", chain(a.handler.active))

	a.Server.Handler = mux
	return a.BaseAPI.Start()
}

func (a *AdminApi) StopServer(ctx context.Context) error {
	return a.BaseAPI.Stop(ctx)
}
