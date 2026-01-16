package middleware

import (
	"context"
	"fmt"

	"ride-hail/internal/auth"
	"ride-hail/pkg/uuid"
)

// GetUserIDFromContext extracts the user ID from JWT claims in the request context.
// Returns an error if the context doesn't contain valid claims.
func GetUserIDFromContext(ctx context.Context) (uuid.UUID, error) {
	claims, ok := ctx.Value(UserContextKey).(auth.JWTClaims)
	if !ok {
		return uuid.UUID{}, fmt.Errorf("unauthorized: invalid user context")
	}
	return claims.UserID, nil
}

// GetUserRoleFromContext extracts the user role from JWT claims in the request context.
// Returns an error if the context doesn't contain valid claims.
func GetUserRoleFromContext(ctx context.Context) (string, error) {
	claims, ok := ctx.Value(UserContextKey).(auth.JWTClaims)
	if !ok {
		return "", fmt.Errorf("unauthorized: invalid user context")
	}
	return claims.Role, nil
}

// GetClaimsFromContext extracts the full JWT claims from the request context.
// Returns an error if the context doesn't contain valid claims.
func GetClaimsFromContext(ctx context.Context) (auth.JWTClaims, error) {
	claims, ok := ctx.Value(UserContextKey).(auth.JWTClaims)
	if !ok {
		return auth.JWTClaims{}, fmt.Errorf("unauthorized: invalid user context")
	}
	return claims, nil
}

// RequireRole checks if the authenticated user has the required role.
// Returns an error if the role doesn't match.
func RequireRole(ctx context.Context, requiredRole string) error {
	role, err := GetUserRoleFromContext(ctx)
	if err != nil {
		return err
	}
	if role != requiredRole {
		return fmt.Errorf("forbidden: requires %s role", requiredRole)
	}
	return nil
}

// RequireOwnership checks if the authenticated user ID matches the provided ID.
// Returns an error if they don't match.
func RequireOwnership(ctx context.Context, resourceOwnerID uuid.UUID) error {
	userID, err := GetUserIDFromContext(ctx)
	if err != nil {
		return err
	}
	if userID != resourceOwnerID {
		return fmt.Errorf("forbidden: you can only access your own resources")
	}
	return nil
}
