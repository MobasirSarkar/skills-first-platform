// Package service contains the identity service business logic.
package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"

	authv1 "github.com/skills-first/platform/gen/proto/go/auth/v1"
	"github.com/skills-first/platform/pkg/apperr"
	"github.com/skills-first/platform/pkg/interceptor"
	"github.com/skills-first/platform/pkg/logger"
	"github.com/skills-first/platform/services/identity-service/internal/domain"
	"github.com/skills-first/platform/services/identity-service/internal/events"
	"github.com/skills-first/platform/services/identity-service/internal/repository"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

// SessionStore is the minimal Redis surface the service needs.
// Allows test fakes without a live Redis connection.
type SessionStore interface {
	SetActiveSession(ctx context.Context, userID, sessionID string, ttl time.Duration) error
	GetActiveSession(ctx context.Context, userID string) (string, error)
	DeleteActiveSession(ctx context.Context, userID string) error
}

const (
	bcryptCost        = 12
	refreshTokenBytes = 48
)

// TokenPair is the access + refresh token pair returned from auth operations.
type TokenPair struct {
	AccessToken  string
	RefreshToken string // raw token â€” set as httpOnly cookie by handler, not returned in body
	ExpiresAt    time.Time
}

// IdentityService is the core business logic for authentication.
type IdentityService struct {
	users      repository.UserRepo
	tokens     repository.TokenRepo
	sessions   SessionStore
	publisher  *events.Publisher
	jwtSecret  []byte
	jwtExpiry  time.Duration
	refreshTTL time.Duration
}

// NewIdentityService constructs the service with its dependencies.
func NewIdentityService(
	users repository.UserRepo,
	tokens repository.TokenRepo,
	sessions SessionStore,
	publisher *events.Publisher,
	jwtSecret []byte,
	jwtExpiry time.Duration,
	refreshTTL time.Duration,
) *IdentityService {
	return &IdentityService{
		users:      users,
		tokens:     tokens,
		sessions:   sessions,
		publisher:  publisher,
		jwtSecret:  jwtSecret,
		jwtExpiry:  jwtExpiry,
		refreshTTL: refreshTTL,
	}
}

// RegisterCandidate creates a new candidate account and returns a token pair.
func (s *IdentityService) RegisterCandidate(ctx context.Context, email, password, fullName string) (*domain.User, *TokenPair, error) {
	return s.register(ctx, email, password, fullName, domain.RoleCandidate, authv1.UserRole_USER_ROLE_CANDIDATE)
}

// RegisterRecruiter creates a new recruiter account and returns a token pair.
func (s *IdentityService) RegisterRecruiter(ctx context.Context, email, password, fullName string) (*domain.User, *TokenPair, error) {
	return s.register(ctx, email, password, fullName, domain.RoleRecruiter, authv1.UserRole_USER_ROLE_RECRUITER)
}

func (s *IdentityService) register(ctx context.Context, email, password, fullName string, role domain.Role, protoRole authv1.UserRole) (*domain.User, *TokenPair, error) {
	log := logger.FromContext(ctx)

	if email == "" || password == "" || fullName == "" {
		return nil, nil, apperr.New(apperr.CodeInvalidArgument, "email, password, and display_name are required")
	}
	if len(password) < 8 {
		return nil, nil, apperr.New(apperr.CodeInvalidArgument, "password must be at least 8 characters")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return nil, nil, apperr.Wrap(apperr.CodeInternal, "failed to hash password", err)
	}

	user, err := s.users.CreateUser(ctx, &domain.User{
		Email:        email,
		PasswordHash: string(hash),
		FullName:     fullName,
		Role:         role,
	})
	if err != nil {
		if err == domain.ErrEmailTaken {
			return nil, nil, apperr.New(apperr.CodeAlreadyExists, "email already registered")
		}
		return nil, nil, apperr.Wrap(apperr.CodeInternal, "failed to create user", err)
	}

	pair, err := s.issueTokenPair(ctx, user.ID, string(user.Role))
	if err != nil {
		return nil, nil, err
	}

	log.Info("user registered", zap.String("user_id", user.ID), zap.String("role", string(role)))

	go func() {
		_ = s.publisher.UserRegistered(context.Background(), user.ID, protoRole, user.CreatedAt)
	}()

	return user, pair, nil
}

// Login authenticates the user and returns a token pair.
func (s *IdentityService) Login(ctx context.Context, email, password string) (*domain.User, *TokenPair, error) {
	log := logger.FromContext(ctx)

	user, err := s.users.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, nil, apperr.New(apperr.CodeUnauthenticated, "invalid email or password")
	}

	if bcryptErr := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); bcryptErr != nil {
		log.Warn("login failed: wrong password", zap.String("email", email))
		return nil, nil, apperr.New(apperr.CodeUnauthenticated, "invalid email or password")
	}

	// Revoke any existing session so old refresh tokens become invalid on next use.
	_ = s.sessions.DeleteActiveSession(ctx, user.ID)

	pair, err := s.issueTokenPair(ctx, user.ID, string(user.Role))
	if err != nil {
		return nil, nil, err
	}

	log.Info("user logged in", zap.String("user_id", user.ID))
	return user, pair, nil
}

// RefreshToken exchanges a valid refresh token for a new token pair.
// Also validates that the token belongs to the currently active session (single-session guard).
func (s *IdentityService) RefreshToken(ctx context.Context, refreshToken string) (*TokenPair, error) {
	stored, err := s.tokens.GetRefreshTokenByHash(ctx, tokenHash(refreshToken))
	if err != nil {
		return nil, apperr.New(apperr.CodeUnauthenticated, "invalid refresh token")
	}
	if stored.UsedAt != nil {
		return nil, apperr.New(apperr.CodeUnauthenticated, "refresh token already used")
	}
	if time.Now().After(stored.ExpiresAt) {
		return nil, apperr.New(apperr.CodeUnauthenticated, "refresh token expired")
	}

	// Validate single-session: the stored session_id must match what's in Redis.
	activeSessionID, redisErr := s.sessions.GetActiveSession(ctx, stored.UserID)
	if redisErr != nil || activeSessionID != stored.SessionID {
		return nil, apperr.New(apperr.CodeUnauthenticated, domain.ErrSessionInvalidated.Error())
	}

	if err := s.tokens.MarkRefreshTokenUsed(ctx, stored.ID); err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to rotate token", err)
	}

	user, err := s.users.GetUserByID(ctx, stored.UserID)
	if err != nil {
		return nil, apperr.New(apperr.CodeUnauthenticated, "user not found")
	}

	return s.issueTokenPair(ctx, user.ID, string(user.Role))
}

// Logout revokes the given refresh token and clears the Redis session (idempotent).
func (s *IdentityService) Logout(ctx context.Context, refreshToken string) error {
	stored, err := s.tokens.GetRefreshTokenByHash(ctx, tokenHash(refreshToken))
	if err != nil {
		return nil // already gone â€” idempotent
	}
	_ = s.tokens.MarkRefreshTokenUsed(ctx, stored.ID)
	_ = s.sessions.DeleteActiveSession(ctx, stored.UserID)
	return nil
}

// ValidateToken verifies a JWT and returns the embedded claims.
func (s *IdentityService) ValidateToken(_ context.Context, token string) (userID, role string, err error) {
	claims, parseErr := interceptor.ParseToken(token, s.jwtSecret)
	if parseErr != nil {
		return "", "", apperr.New(apperr.CodeUnauthenticated, "invalid token")
	}
	return claims.UserID, claims.Role, nil
}

// GetCurrentUser returns the user for the authenticated request.
func (s *IdentityService) GetCurrentUser(ctx context.Context) (*domain.User, error) {
	userID := interceptor.UserIDFromContext(ctx)
	if userID == "" {
		return nil, apperr.New(apperr.CodeUnauthenticated, "not authenticated")
	}
	user, err := s.users.GetUserByID(ctx, userID)
	if err != nil {
		return nil, apperr.New(apperr.CodeNotFound, "user not found")
	}
	return user, nil
}

// issueTokenPair creates a JWT access token and a fresh refresh token stored in DB + Redis.
func (s *IdentityService) issueTokenPair(ctx context.Context, userID, role string) (*TokenPair, error) {
	accessToken, err := interceptor.IssueToken(userID, role, s.jwtExpiry, s.jwtSecret)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to issue access token", err)
	}

	rawRefresh, err := generateToken()
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to generate refresh token", err)
	}

	sessionID, err := generateSessionID()
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to generate session id", err)
	}

	expiresAt := time.Now().Add(s.refreshTTL)
	if _, err := s.tokens.CreateRefreshToken(ctx, &domain.RefreshToken{
		UserID:    userID,
		TokenHash: tokenHash(rawRefresh),
		SessionID: sessionID,
		ExpiresAt: expiresAt,
	}); err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to store refresh token", err)
	}

	if err := s.sessions.SetActiveSession(ctx, userID, sessionID, s.refreshTTL); err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to set session", err)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		ExpiresAt:    time.Now().Add(s.jwtExpiry),
	}, nil
}

func generateToken() (string, error) {
	b := make([]byte, refreshTokenBytes)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

func generateSessionID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate session id: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// tokenHash returns the SHA-256 hex digest of a token.
// Raw tokens are never persisted â€” only their hash is stored.
func tokenHash(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}


