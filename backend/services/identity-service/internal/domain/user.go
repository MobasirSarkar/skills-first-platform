package domain

import (
	"errors"
	"time"
)

// Role represents a user's role in the platform.
type Role string

const (
	RoleCandidate Role = "USER_ROLE_CANDIDATE"
	RoleRecruiter Role = "USER_ROLE_RECRUITER"
	RoleAdmin     Role = "USER_ROLE_ADMIN"
)

// User is the identity service's user entity.
type User struct {
	ID           string
	Email        string
	PasswordHash string
	FullName     string
	Role         Role
	AvatarURL    string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// RefreshToken is a single-use refresh token row.
type RefreshToken struct {
	ID        string
	UserID    string
	TokenHash string
	SessionID string    // tracks which login session this token belongs to
	ExpiresAt time.Time
	UsedAt    *time.Time
	CreatedAt time.Time
}

// Domain errors.
var (
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidPassword    = errors.New("invalid email or password")
	ErrTokenExpired       = errors.New("refresh token expired")
	ErrTokenUsed          = errors.New("refresh token already used")
	ErrTokenNotFound      = errors.New("refresh token not found")
	ErrUserNotFound       = errors.New("user not found")
	ErrAlreadyLoggedIn    = errors.New("already logged in on another device — please log out first")
	ErrSessionInvalidated = errors.New("session invalidated — please log in again")
)
