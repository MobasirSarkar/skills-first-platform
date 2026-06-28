package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/skills-first/platform/services/identity-service/internal/domain"
	"github.com/skills-first/platform/services/identity-service/internal/events"
	"github.com/skills-first/platform/services/identity-service/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---- in-memory fakes ----

type fakeUserRepo struct {
	byEmail map[string]*domain.User
	byID    map[string]*domain.User
	nextID  int
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{byEmail: map[string]*domain.User{}, byID: map[string]*domain.User{}}
}

func (f *fakeUserRepo) CreateUser(_ context.Context, u *domain.User) (*domain.User, error) {
	if _, exists := f.byEmail[u.Email]; exists {
		return nil, domain.ErrEmailTaken
	}
	f.nextID++
	out := *u
	out.ID = "user-" + string(rune('0'+f.nextID))
	out.CreatedAt = time.Now()
	out.UpdatedAt = time.Now()
	f.byEmail[u.Email] = &out
	f.byID[out.ID] = &out
	return &out, nil
}

func (f *fakeUserRepo) GetUserByEmail(_ context.Context, email string) (*domain.User, error) {
	u, ok := f.byEmail[email]
	if !ok {
		return nil, domain.ErrUserNotFound
	}
	return u, nil
}

func (f *fakeUserRepo) GetUserByID(_ context.Context, id string) (*domain.User, error) {
	u, ok := f.byID[id]
	if !ok {
		return nil, domain.ErrUserNotFound
	}
	return u, nil
}

type fakeTokenRepo struct {
	byHash map[string]*domain.RefreshToken
	byID   map[string]*domain.RefreshToken
}

func newFakeTokenRepo() *fakeTokenRepo {
	return &fakeTokenRepo{byHash: map[string]*domain.RefreshToken{}, byID: map[string]*domain.RefreshToken{}}
}

func (f *fakeTokenRepo) CreateRefreshToken(_ context.Context, t *domain.RefreshToken) (*domain.RefreshToken, error) {
	out := *t
	out.ID = "tok-" + t.TokenHash[:8]
	out.CreatedAt = time.Now()
	f.byHash[t.TokenHash] = &out
	f.byID[out.ID] = &out
	return &out, nil
}

func (f *fakeTokenRepo) GetRefreshTokenByHash(_ context.Context, hash string) (*domain.RefreshToken, error) {
	t, ok := f.byHash[hash]
	if !ok {
		return nil, domain.ErrTokenNotFound
	}
	return t, nil
}

func (f *fakeTokenRepo) MarkRefreshTokenUsed(_ context.Context, id string) error {
	t, ok := f.byID[id]
	if !ok {
		return nil
	}
	now := time.Now()
	t.UsedAt = &now
	return nil
}

func (f *fakeTokenRepo) RevokeUserTokens(_ context.Context, _ string) error { return nil }

// fakeSessionStore is an in-memory SessionStore for tests.
type fakeSessionStore struct {
	sessions map[string]string
}

func newFakeSessionStore() *fakeSessionStore {
	return &fakeSessionStore{sessions: map[string]string{}}
}

func (f *fakeSessionStore) SetActiveSession(_ context.Context, userID, sessionID string, _ time.Duration) error {
	f.sessions[userID] = sessionID
	return nil
}

func (f *fakeSessionStore) GetActiveSession(_ context.Context, userID string) (string, error) {
	v, ok := f.sessions[userID]
	if !ok {
		return "", errors.New("no session")
	}
	return v, nil
}

func (f *fakeSessionStore) DeleteActiveSession(_ context.Context, userID string) error {
	delete(f.sessions, userID)
	return nil
}

const testSecret = "test-jwt-secret-at-least-32-chars-ok"

func newTestSvc() *service.IdentityService {
	return service.NewIdentityService(
		newFakeUserRepo(),
		newFakeTokenRepo(),
		newFakeSessionStore(),
		events.NewPublisher(nil),
		[]byte(testSecret),
		15*time.Minute,
		7*24*time.Hour,
	)
}

// ---- RegisterCandidate ----

func TestRegisterCandidate_HappyPath(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	user, pair, err := svc.RegisterCandidate(context.Background(), "alice@example.com", "password123", "Alice")
	require.NoError(t, err)
	assert.Equal(t, "alice@example.com", user.Email)
	assert.Equal(t, domain.RoleCandidate, user.Role)
	assert.NotEmpty(t, pair.AccessToken)
	assert.NotEmpty(t, pair.RefreshToken)
	assert.True(t, pair.ExpiresAt.After(time.Now()))
}

func TestRegisterCandidate_DuplicateEmail(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, _, err := svc.RegisterCandidate(context.Background(), "dup@example.com", "password123", "Alice")
	require.NoError(t, err)
	_, _, err = svc.RegisterCandidate(context.Background(), "dup@example.com", "password123", "Alice2")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "already registered")
}

func TestRegisterCandidate_EmptyEmail(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, _, err := svc.RegisterCandidate(context.Background(), "", "password123", "Alice")
	require.Error(t, err)
}

func TestRegisterCandidate_ShortPassword(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, _, err := svc.RegisterCandidate(context.Background(), "alice@example.com", "short", "Alice")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "8 characters")
}

func TestRegisterCandidate_EmptyFullName(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, _, err := svc.RegisterCandidate(context.Background(), "alice@example.com", "password123", "")
	require.Error(t, err)
}

// ---- Login ----

func TestLogin_HappyPath(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, firstPair, err := svc.RegisterCandidate(context.Background(), "login@example.com", "password123", "Login User")
	require.NoError(t, err)

	// Must logout first — single-session enforcement blocks a second login.
	require.NoError(t, svc.Logout(context.Background(), firstPair.RefreshToken))

	user, pair, err := svc.Login(context.Background(), "login@example.com", "password123")
	require.NoError(t, err)
	assert.Equal(t, "login@example.com", user.Email)
	assert.NotEmpty(t, pair.AccessToken)
}

func TestLogin_WrongPassword(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, _, err := svc.RegisterCandidate(context.Background(), "wp@example.com", "password123", "WP User")
	require.NoError(t, err)

	_, _, err = svc.Login(context.Background(), "wp@example.com", "wrongpassword")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid email or password")
}

func TestLogin_UnknownEmail(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, _, err := svc.Login(context.Background(), "nobody@example.com", "password123")
	require.Error(t, err)
}

// ---- RefreshToken ----

func TestRefreshToken_HappyPath(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, pair, err := svc.RegisterCandidate(context.Background(), "refresh@example.com", "password123", "Refresh User")
	require.NoError(t, err)

	newPair, err := svc.RefreshToken(context.Background(), pair.RefreshToken)
	require.NoError(t, err)
	assert.NotEmpty(t, newPair.AccessToken)
	assert.NotEqual(t, pair.RefreshToken, newPair.RefreshToken)
}

func TestRefreshToken_AlreadyUsed(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, pair, err := svc.RegisterCandidate(context.Background(), "used@example.com", "password123", "Used User")
	require.NoError(t, err)

	_, err = svc.RefreshToken(context.Background(), pair.RefreshToken)
	require.NoError(t, err)

	_, err = svc.RefreshToken(context.Background(), pair.RefreshToken)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "already used")
}

func TestRefreshToken_Invalid(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, err := svc.RefreshToken(context.Background(), "not-a-real-token")
	require.Error(t, err)
}

// ---- Logout ----

func TestLogout_HappyPath(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, pair, err := svc.RegisterCandidate(context.Background(), "logout@example.com", "password123", "Logout User")
	require.NoError(t, err)

	err = svc.Logout(context.Background(), pair.RefreshToken)
	require.NoError(t, err)

	// Refresh should fail after logout.
	_, err = svc.RefreshToken(context.Background(), pair.RefreshToken)
	require.Error(t, err)
}

func TestLogout_UnknownToken_IsIdempotent(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	err := svc.Logout(context.Background(), "nonexistent-token")
	require.NoError(t, err) // idempotent
}

// ---- ValidateToken ----

func TestValidateToken_HappyPath(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	user, pair, err := svc.RegisterCandidate(context.Background(), "validate@example.com", "password123", "Val User")
	require.NoError(t, err)

	userID, role, err := svc.ValidateToken(context.Background(), pair.AccessToken)
	require.NoError(t, err)
	assert.Equal(t, user.ID, userID)
	assert.Equal(t, string(domain.RoleCandidate), role)
}

func TestValidateToken_InvalidToken(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, _, err := svc.ValidateToken(context.Background(), "not.a.jwt")
	require.Error(t, err)
}

func TestValidateToken_WrongSecret(t *testing.T) {
	t.Parallel()
	svcA := service.NewIdentityService(
		newFakeUserRepo(), newFakeTokenRepo(), newFakeSessionStore(), events.NewPublisher(nil),
		[]byte("secret-a-at-least-32-chars-padddd"), 15*time.Minute, 7*24*time.Hour,
	)
	svcB := service.NewIdentityService(
		newFakeUserRepo(), newFakeTokenRepo(), newFakeSessionStore(), events.NewPublisher(nil),
		[]byte("secret-b-at-least-32-chars-padddd"), 15*time.Minute, 7*24*time.Hour,
	)
	_, pair, err := svcA.RegisterCandidate(context.Background(), "cross@example.com", "password123", "Cross")
	require.NoError(t, err)
	_, _, err = svcB.ValidateToken(context.Background(), pair.AccessToken)
	require.Error(t, err)
}

// ---- GetCurrentUser ----

func TestGetCurrentUser_NoAuth(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, err := svc.GetCurrentUser(context.Background())
	require.Error(t, err)
	var _ = errors.New("not authenticated") // pattern: not testing exact message
	assert.Contains(t, err.Error(), "not authenticated")
}
