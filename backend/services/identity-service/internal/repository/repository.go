// Package repository defines the persistence contract for the identity service.
package repository

import (
	"context"

	"github.com/skills-first/platform/services/identity-service/internal/domain"
)

// UserRepo is the persistence interface for user accounts.
type UserRepo interface {
	CreateUser(ctx context.Context, u *domain.User) (*domain.User, error)
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	GetUserByID(ctx context.Context, id string) (*domain.User, error)
}

// TokenRepo is the persistence interface for refresh tokens.
type TokenRepo interface {
	CreateRefreshToken(ctx context.Context, t *domain.RefreshToken) (*domain.RefreshToken, error)
	GetRefreshTokenByHash(ctx context.Context, hash string) (*domain.RefreshToken, error)
	MarkRefreshTokenUsed(ctx context.Context, id string) error
	RevokeUserTokens(ctx context.Context, userID string) error
}
