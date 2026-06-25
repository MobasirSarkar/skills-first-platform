package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/skills-first/platform/services/identity-service/internal/domain"
)

// pgUserRepo implements UserRepo over a pgx pool.
type pgUserRepo struct {
	pool *pgxpool.Pool
}

// NewUserRepo creates a Postgres-backed UserRepo.
func NewUserRepo(pool *pgxpool.Pool) UserRepo {
	return &pgUserRepo{pool: pool}
}

func (r *pgUserRepo) CreateUser(ctx context.Context, u *domain.User) (*domain.User, error) {
	const q = `
		INSERT INTO users (email, password_hash, display_name, role, avatar_url)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, email, password_hash, display_name, role, avatar_url, created_at, updated_at`

	row := r.pool.QueryRow(ctx, q,
		u.Email, u.PasswordHash, u.FullName, string(u.Role), u.AvatarURL,
	)
	out := &domain.User{}
	var role string
	if err := row.Scan(
		&out.ID, &out.Email, &out.PasswordHash, &out.FullName,
		&role, &out.AvatarURL, &out.CreatedAt, &out.UpdatedAt,
	); err != nil {
		if isUniqueViolation(err) {
			return nil, domain.ErrEmailTaken
		}
		return nil, fmt.Errorf("CreateUser: %w", err)
	}
	out.Role = domain.Role(role)
	return out, nil
}

func (r *pgUserRepo) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	const q = `
		SELECT id, email, password_hash, display_name, role, avatar_url, created_at, updated_at
		FROM users WHERE email = $1`

	return r.scanUser(r.pool.QueryRow(ctx, q, email))
}

func (r *pgUserRepo) GetUserByID(ctx context.Context, id string) (*domain.User, error) {
	const q = `
		SELECT id, email, password_hash, display_name, role, avatar_url, created_at, updated_at
		FROM users WHERE id = $1`

	return r.scanUser(r.pool.QueryRow(ctx, q, id))
}

func (r *pgUserRepo) scanUser(row pgx.Row) (*domain.User, error) {
	out := &domain.User{}
	var role string
	if err := row.Scan(
		&out.ID, &out.Email, &out.PasswordHash, &out.FullName,
		&role, &out.AvatarURL, &out.CreatedAt, &out.UpdatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("scanUser: %w", err)
	}
	out.Role = domain.Role(role)
	return out, nil
}

// pgTokenRepo implements TokenRepo over a pgx pool.
type pgTokenRepo struct {
	pool *pgxpool.Pool
}

// NewTokenRepo creates a Postgres-backed TokenRepo.
func NewTokenRepo(pool *pgxpool.Pool) TokenRepo {
	return &pgTokenRepo{pool: pool}
}

func (r *pgTokenRepo) CreateRefreshToken(ctx context.Context, t *domain.RefreshToken) (*domain.RefreshToken, error) {
	const q = `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, token_hash, expires_at, used_at, created_at`

	out := &domain.RefreshToken{}
	err := r.pool.QueryRow(ctx, q, t.UserID, t.TokenHash, t.ExpiresAt).Scan(
		&out.ID, &out.UserID, &out.TokenHash, &out.ExpiresAt, &out.UsedAt, &out.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("CreateRefreshToken: %w", err)
	}
	return out, nil
}

func (r *pgTokenRepo) GetRefreshTokenByHash(ctx context.Context, hash string) (*domain.RefreshToken, error) {
	const q = `
		SELECT id, user_id, token_hash, expires_at, used_at, created_at
		FROM refresh_tokens WHERE token_hash = $1`

	out := &domain.RefreshToken{}
	err := r.pool.QueryRow(ctx, q, hash).Scan(
		&out.ID, &out.UserID, &out.TokenHash, &out.ExpiresAt, &out.UsedAt, &out.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrTokenNotFound
		}
		return nil, fmt.Errorf("GetRefreshTokenByHash: %w", err)
	}
	return out, nil
}

func (r *pgTokenRepo) MarkRefreshTokenUsed(ctx context.Context, id string) error {
	const q = `UPDATE refresh_tokens SET used_at = $1 WHERE id = $2`
	if _, err := r.pool.Exec(ctx, q, time.Now(), id); err != nil {
		return fmt.Errorf("MarkRefreshTokenUsed: %w", err)
	}
	return nil
}

func (r *pgTokenRepo) RevokeUserTokens(ctx context.Context, userID string) error {
	const q = `UPDATE refresh_tokens SET used_at = $1 WHERE user_id = $2 AND used_at IS NULL`
	if _, err := r.pool.Exec(ctx, q, time.Now(), userID); err != nil {
		return fmt.Errorf("RevokeUserTokens: %w", err)
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
