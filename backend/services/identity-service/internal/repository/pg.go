package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/skills-first/platform/services/identity-service/gen"
	"github.com/skills-first/platform/services/identity-service/internal/domain"
)

// --- CandidateRepo ---

type pgUserRepo struct{ q *gen.Queries }

func NewUserRepo(pool *pgxpool.Pool) UserRepo { return &pgUserRepo{q: gen.New(pool)} }

func (r *pgUserRepo) CreateUser(ctx context.Context, u *domain.User) (*domain.User, error) {
	row, err := r.q.CreateUser(ctx, gen.CreateUserParams{
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
		DisplayName:  u.FullName,
		Role:         string(u.Role),
		AvatarUrl:    u.AvatarURL,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, domain.ErrEmailTaken
		}
		return nil, fmt.Errorf("CreateUser: %w", err)
	}
	return toDomainUser(row), nil
}

func (r *pgUserRepo) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	row, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("GetUserByEmail: %w", err)
	}
	return toDomainUser(row), nil
}

func (r *pgUserRepo) GetUserByID(ctx context.Context, id string) (*domain.User, error) {
	row, err := r.q.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("GetUserByID: %w", err)
	}
	return toDomainUser(row), nil
}

// --- TokenRepo ---

type pgTokenRepo struct{ q *gen.Queries }

func NewTokenRepo(pool *pgxpool.Pool) TokenRepo { return &pgTokenRepo{q: gen.New(pool)} }

func (r *pgTokenRepo) CreateRefreshToken(ctx context.Context, t *domain.RefreshToken) (*domain.RefreshToken, error) {
	row, err := r.q.CreateRefreshToken(ctx, gen.CreateRefreshTokenParams{
		UserID:    t.UserID,
		TokenHash: t.TokenHash,
		SessionID: t.SessionID,
		ExpiresAt: pgtype.Timestamptz{Time: t.ExpiresAt, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("CreateRefreshToken: %w", err)
	}
	return toDomainRefreshToken(row), nil
}

func (r *pgTokenRepo) GetRefreshTokenByHash(ctx context.Context, hash string) (*domain.RefreshToken, error) {
	row, err := r.q.GetRefreshTokenByHash(ctx, hash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrTokenNotFound
		}
		return nil, fmt.Errorf("GetRefreshTokenByHash: %w", err)
	}
	return toDomainRefreshToken(row), nil
}

func (r *pgTokenRepo) MarkRefreshTokenUsed(ctx context.Context, id string) error {
	if err := r.q.MarkRefreshTokenUsed(ctx, id); err != nil {
		return fmt.Errorf("MarkRefreshTokenUsed: %w", err)
	}
	return nil
}

func (r *pgTokenRepo) RevokeUserTokens(ctx context.Context, userID string) error {
	if err := r.q.RevokeUserTokens(ctx, userID); err != nil {
		return fmt.Errorf("RevokeUserTokens: %w", err)
	}
	return nil
}

// --- domain mappers ---

func toDomainUser(r gen.User) *domain.User {
	return &domain.User{
		ID:           r.ID,
		Email:        r.Email,
		PasswordHash: r.PasswordHash,
		FullName:     r.DisplayName,
		Role:         domain.Role(r.Role),
		AvatarURL:    r.AvatarUrl,
		CreatedAt:    r.CreatedAt.Time,
		UpdatedAt:    r.UpdatedAt.Time,
	}
}

func toDomainRefreshToken(r gen.RefreshToken) *domain.RefreshToken {
	out := &domain.RefreshToken{
		ID:        r.ID,
		UserID:    r.UserID,
		TokenHash: r.TokenHash,
		SessionID: r.SessionID,
		ExpiresAt: r.ExpiresAt.Time,
		CreatedAt: r.CreatedAt.Time,
	}
	if r.UsedAt.Valid {
		out.UsedAt = &r.UsedAt.Time
	}
	return out
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
