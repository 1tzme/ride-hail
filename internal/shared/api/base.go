package api

import (
	"context"
	"net/http"

	"ride-hail/internal/auth"
	"ride-hail/internal/middleware"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/ws"
)

// BaseAPI contains common API infrastructure
type BaseAPI struct {
	Server           *http.Server
	AuthMiddleware   middleware.Middleware
	WebsocketManager *ws.Manager
}

// NewBaseAPI creates a base API with common infrastructure
func NewBaseAPI(authService *auth.AuthService, port string, role core.UserRole, withWebsocket bool) *BaseAPI {
	base := &BaseAPI{
		Server: &http.Server{
			Addr: ":" + port,
		},
		AuthMiddleware: middleware.AuthMiddleware(*authService, role),
	}

	if withWebsocket {
		base.WebsocketManager = ws.NewManager()
	}

	return base
}

// Start starts the HTTP server
func (b *BaseAPI) Start() error {
	return b.Server.ListenAndServe()
}

// Stop gracefully shuts down the HTTP server
func (b *BaseAPI) Stop(ctx context.Context) error {
	return b.Server.Shutdown(ctx)
}

// AuthChain creates a middleware chain with logging and authentication
func (b *BaseAPI) AuthChain() middleware.Middleware {
	return middleware.CreateMiddlewareChain(middleware.LoggingMiddleware, b.AuthMiddleware)
}

// LoggingOnly returns just the logging middleware
func (b *BaseAPI) LoggingOnly() func(http.HandlerFunc) http.HandlerFunc {
	return middleware.LoggingMiddleware
}
