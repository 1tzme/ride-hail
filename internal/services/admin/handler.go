package admin

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"ride-hail/internal/auth"
	"ride-hail/internal/shared/core"
	"ride-hail/internal/shared/httputil"
)

type handler struct {
	service AdminService
	auth    *auth.AuthService
}

func newHandler(service AdminService, auth *auth.AuthService) *handler {
	return &handler{
		service: service,
		auth:    auth,
	}
}

func (h handler) overview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	ctx := r.Context()

	// Extract and verify admin role
	if err := httputil.RequireAdmin(r); err != nil {
		userID, _ := httputil.GetUserID(r)
		role, _ := httputil.GetUserRole(r)
		slog.Warn("unauthorized admin access attempt",
			slog.String("user_id", userID.String()),
			slog.String("role", role))
		httputil.WriteForbidden(w, "Admin access required")
		return
	}

	// Audit log: Admin accessed overview
	adminID, _ := httputil.GetUserID(r)
	slog.Info("admin accessed system overview",
		slog.String("admin_id", adminID.String()),
		slog.String("action", "view_overview"))

	// Get system metrics
	metrics, err := h.service.GetSystemMetrics(ctx)
	if err != nil {
		slog.Error("Failed to get system metrics",
			slog.String("admin_id", adminID.String()),
			slog.String("error", err.Error()))
		httputil.WriteInternalError(w, "")
		return
	}

	// Get driver distribution
	driverDist, err := h.service.GetDriverDistribution(ctx)
	if err != nil {
		slog.Error("Failed to get driver distribution",
			slog.String("admin_id", adminID.String()),
			slog.String("error", err.Error()))
		httputil.WriteInternalError(w, "")
		return
	}

	response := OverviewResponse{
		Timestamp:          time.Now(),
		Metrics:            metrics,
		DriverDistribution: driverDist,
	}

	if err := httputil.WriteJSON(w, http.StatusOK, response); err != nil {
		slog.Error("Failed to encode response", slog.String("error", err.Error()))
	}
}

func (h handler) active(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	ctx := r.Context()

	// Extract and verify admin role
	if err := httputil.RequireAdmin(r); err != nil {
		userID, _ := httputil.GetUserID(r)
		role, _ := httputil.GetUserRole(r)
		slog.Warn("unauthorized admin access attempt to active rides",
			slog.String("user_id", userID.String()),
			slog.String("role", role))
		httputil.WriteForbidden(w, "Admin access required")
		return
	}

	// Parse pagination parameters
	pageStr := r.URL.Query().Get("page")
	pageSizeStr := r.URL.Query().Get("page_size")

	page := 1
	pageSize := 20

	if pageStr != "" {
		if p, err := parsePositiveInt(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if pageSizeStr != "" {
		if ps, err := parsePositiveInt(pageSizeStr); err == nil && ps > 0 && ps <= 100 {
			pageSize = ps
		}
	}

	// Audit log: Admin accessed active rides
	adminID, _ := httputil.GetUserID(r)
	slog.Info("admin accessed active rides list",
		slog.String("admin_id", adminID.String()),
		slog.String("action", "view_active_rides"),
		slog.Int("page", page),
		slog.Int("page_size", pageSize))

	// Get active rides
	rides, totalCount, err := h.service.GetActiveRides(ctx, page, pageSize)
	if err != nil {
		slog.Error("Failed to get active rides",
			slog.String("admin_id", adminID.String()),
			slog.Int("page", page),
			slog.Int("page_size", pageSize),
			slog.String("error", err.Error()))
		httputil.WriteInternalError(w, "")
		return
	}

	response := ActiveRidesResponse{
		Rides:      rides,
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
	}

	if err := httputil.WriteJSON(w, http.StatusOK, response); err != nil {
		slog.Error("Failed to encode response", slog.String("error", err.Error()))
	}
}

func parsePositiveInt(s string) (int, error) {
	var n int
	if _, err := fmt.Sscanf(s, "%d", &n); err != nil {
		return 0, err
	}
	if n < 0 {
		return 0, fmt.Errorf("negative number")
	}
	return n, nil
}

func (h handler) signUp(w http.ResponseWriter, r *http.Request) {
	var input auth.RegisterInput
	if err := httputil.DecodeJSONBody(r, &input); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}

	token, err := h.auth.SignUp(r.Context(), input, core.UserRoleAdmin)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "failed to register user: "+err.Error())
		return
	}

	w.WriteHeader(http.StatusCreated)
	_, _ = w.Write([]byte(token))
}

func (h handler) login(w http.ResponseWriter, r *http.Request) {
	var input auth.LoginInput
	if err := httputil.DecodeJSONBody(r, &input); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}

	token, err := h.auth.LogIn(r.Context(), input)
	if err != nil {
		httputil.WriteUnauthorized(w, "failed to login: "+err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(token))
}
