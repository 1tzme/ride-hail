package httputil

import (
	"net/http"

	"ride-hail/internal/middleware"
	"ride-hail/internal/shared/core"
	"ride-hail/pkg/uuid"
)

// GetUserID extracts user ID from request context
func GetUserID(r *http.Request) (uuid.UUID, error) {
	return middleware.GetUserIDFromContext(r.Context())
}

// GetUserRole extracts user role from request context
func GetUserRole(r *http.Request) (string, error) {
	return middleware.GetUserRoleFromContext(r.Context())
}

// RequireRole checks if user has required role
func RequireRole(r *http.Request, role string) error {
	return middleware.RequireRole(r.Context(), role)
}

// RequirePassenger checks if user is a passenger
func RequirePassenger(r *http.Request) error {
	return RequireRole(r, core.UserRolePassenger.String())
}

// RequireDriver checks if user is a driver
func RequireDriver(r *http.Request) error {
	return RequireRole(r, core.UserRoleDriver.String())
}

// RequireAdmin checks if user is an admin
func RequireAdmin(r *http.Request) error {
	return RequireRole(r, core.UserRoleAdmin.String())
}

// GetPathValue is a wrapper for r.PathValue with common usage
func GetPathValue(r *http.Request, key string) string {
	return r.PathValue(key)
}

// GetPathUUID gets a UUID from path parameter
func GetPathUUID(r *http.Request, key string) (uuid.UUID, error) {
	val := r.PathValue(key)
	return uuid.FromString(val)
}
