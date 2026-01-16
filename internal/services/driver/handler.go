package driver

import (
	"net/http"

	// TODO: Uncomment when implementing driver handlers
	// "ride-hail/internal/middleware"
	// "ride-hail/internal/shared/core"
	// "ride-hail/pkg/uuid"
)

type handler struct {
	service DriverService
}

func newHandler(service DriverService) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) online(w http.ResponseWriter, r *http.Request) {
	// TODO: Uncomment authorization when implementing
	// // Verify user has DRIVER role
	// if err := middleware.RequireRole(r.Context(), core.UserRoleDriver.String()); err != nil {
	// 	http.Error(w, err.Error(), http.StatusForbidden)
	// 	return
	// }

	// // Extract driver ID from URL path
	// driverIDStr := r.PathValue("id")
	// if driverIDStr == "" {
	// 	http.Error(w, "driver ID is required", http.StatusBadRequest)
	// 	return
	// }

	// driverID, err := uuid.FromString(driverIDStr)
	// if err != nil {
	// 	http.Error(w, "invalid driver ID format", http.StatusBadRequest)
	// 	return
	// }

	// // Verify the authenticated user is the driver
	// if err := middleware.RequireOwnership(r.Context(), driverID); err != nil {
	// 	http.Error(w, "forbidden: you can only manage your own driver account", http.StatusForbidden)
	// 	return
	// }

	w.WriteHeader(http.StatusNotImplemented)
}

func (h *handler) offline(w http.ResponseWriter, r *http.Request) {
	// TODO: Uncomment authorization when implementing
	// // Verify user has DRIVER role
	// if err := middleware.RequireRole(r.Context(), core.UserRoleDriver.String()); err != nil {
	// 	http.Error(w, err.Error(), http.StatusForbidden)
	// 	return
	// }

	// // Extract driver ID from URL path
	// driverIDStr := r.PathValue("id")
	// if driverIDStr == "" {
	// 	http.Error(w, "driver ID is required", http.StatusBadRequest)
	// 	return
	// }

	// driverID, err := uuid.FromString(driverIDStr)
	// if err != nil {
	// 	http.Error(w, "invalid driver ID format", http.StatusBadRequest)
	// 	return
	// }

	// // Verify the authenticated user is the driver
	// if err := middleware.RequireOwnership(r.Context(), driverID); err != nil {
	// 	http.Error(w, "forbidden: you can only manage your own driver account", http.StatusForbidden)
	// 	return
	// }

	w.WriteHeader(http.StatusNotImplemented)
}

func (h *handler) location(w http.ResponseWriter, r *http.Request) {
	// TODO: Uncomment authorization when implementing
	// // Verify user has DRIVER role
	// if err := middleware.RequireRole(r.Context(), core.UserRoleDriver.String()); err != nil {
	// 	http.Error(w, err.Error(), http.StatusForbidden)
	// 	return
	// }

	// // Extract driver ID from URL path
	// driverIDStr := r.PathValue("id")
	// if driverIDStr == "" {
	// 	http.Error(w, "driver ID is required", http.StatusBadRequest)
	// 	return
	// }

	// driverID, err := uuid.FromString(driverIDStr)
	// if err != nil {
	// 	http.Error(w, "invalid driver ID format", http.StatusBadRequest)
	// 	return
	// }

	// // Verify the authenticated user is the driver
	// if err := middleware.RequireOwnership(r.Context(), driverID); err != nil {
	// 	http.Error(w, "forbidden: you can only update your own location", http.StatusForbidden)
	// 	return
	// }

	w.WriteHeader(http.StatusNotImplemented)
}

func (h *handler) start(w http.ResponseWriter, r *http.Request) {
	// TODO: Uncomment authorization when implementing
	// // Verify user has DRIVER role
	// if err := middleware.RequireRole(r.Context(), core.UserRoleDriver.String()); err != nil {
	// 	http.Error(w, err.Error(), http.StatusForbidden)
	// 	return
	// }

	// // Extract driver ID from URL path
	// driverIDStr := r.PathValue("id")
	// if driverIDStr == "" {
	// 	http.Error(w, "driver ID is required", http.StatusBadRequest)
	// 	return
	// }

	// driverID, err := uuid.FromString(driverIDStr)
	// if err != nil {
	// 	http.Error(w, "invalid driver ID format", http.StatusBadRequest)
	// 	return
	// }

	// // Verify the authenticated user is the driver
	// if err := middleware.RequireOwnership(r.Context(), driverID); err != nil {
	// 	http.Error(w, "forbidden: you can only manage your own rides", http.StatusForbidden)
	// 	return
	// }

	w.WriteHeader(http.StatusNotImplemented)
}

func (h *handler) complete(w http.ResponseWriter, r *http.Request) {
	// TODO: Uncomment authorization when implementing
	// // Verify user has DRIVER role
	// if err := middleware.RequireRole(r.Context(), core.UserRoleDriver.String()); err != nil {
	// 	http.Error(w, err.Error(), http.StatusForbidden)
	// 	return
	// }

	// // Extract driver ID from URL path
	// driverIDStr := r.PathValue("id")
	// if driverIDStr == "" {
	// 	http.Error(w, "driver ID is required", http.StatusBadRequest)
	// 	return
	// }

	// driverID, err := uuid.FromString(driverIDStr)
	// if err != nil {
	// 	http.Error(w, "invalid driver ID format", http.StatusBadRequest)
	// 	return
	// }

	// // Verify the authenticated user is the driver
	// if err := middleware.RequireOwnership(r.Context(), driverID); err != nil {
	// 	http.Error(w, "forbidden: you can only manage your own rides", http.StatusForbidden)
	// 	return
	// }

	w.WriteHeader(http.StatusNotImplemented)
}

func (h *handler) websocket(w http.ResponseWriter, r *http.Request) {
	// TODO: Uncomment authorization when implementing
	// // Verify user has DRIVER role
	// if err := middleware.RequireRole(r.Context(), core.UserRoleDriver.String()); err != nil {
	// 	http.Error(w, err.Error(), http.StatusForbidden)
	// 	return
	// }

	// // Extract driver ID from URL path
	// driverIDStr := r.PathValue("id")
	// if driverIDStr == "" {
	// 	http.Error(w, "driver ID is required", http.StatusBadRequest)
	// 	return
	// }

	// driverID, err := uuid.FromString(driverIDStr)
	// if err != nil {
	// 	http.Error(w, "invalid driver ID format", http.StatusBadRequest)
	// 	return
	// }

	// // Verify the authenticated user is the driver
	// if err := middleware.RequireOwnership(r.Context(), driverID); err != nil {
	// 	http.Error(w, "forbidden: you can only access your own WebSocket connection", http.StatusForbidden)
	// 	return
	// }

	w.WriteHeader(http.StatusNotImplemented)
}
