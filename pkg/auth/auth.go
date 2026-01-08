package auth

import (
	sqlc "ride-hail/shared/types"
)

type AuthService struct {
	queries *sqlc.Queries
}

func NewAuthService(queries *sqlc.Queries) *AuthService {
	return &AuthService{
		queries: queries,
	}
}
