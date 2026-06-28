// Package handler implements the ConnectRPC IdentityService handler.
package handler

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"connectrpc.com/connect"
	authv1 "github.com/skills-first/platform/gen/proto/go/auth/v1"
	"github.com/skills-first/platform/gen/proto/go/auth/v1/authv1connect"
	"github.com/skills-first/platform/pkg/apperr"
	"github.com/skills-first/platform/services/identity-service/internal/domain"
	"github.com/skills-first/platform/services/identity-service/internal/service"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const refreshCookieName = "refresh_token"

// Handler implements authv1connect.IdentityServiceHandler.
type Handler struct {
	authv1connect.UnimplementedIdentityServiceHandler
	svc          *service.IdentityService
	cookieDomain string
	cookieSecure bool
	refreshTTL   time.Duration
}

// New constructs a Handler that delegates to svc.
func New(svc *service.IdentityService, cookieDomain string, cookieSecure bool, refreshTTL time.Duration) *Handler {
	return &Handler{svc: svc, cookieDomain: cookieDomain, cookieSecure: cookieSecure, refreshTTL: refreshTTL}
}

// RegisterCandidate creates a new candidate account.
func (h *Handler) RegisterCandidate(
	ctx context.Context,
	req *connect.Request[authv1.RegisterCandidateRequest],
) (*connect.Response[authv1.RegisterCandidateResponse], error) {
	msg := req.Msg
	user, pair, err := h.svc.RegisterCandidate(ctx, msg.GetEmail(), msg.GetPassword(), msg.GetFullName())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}
	resp := connect.NewResponse(&authv1.RegisterCandidateResponse{
		User:   toUserInfo(user),
		Tokens: toAccessOnly(pair), // refresh token goes in cookie, not body
	})
	h.setRefreshCookie(resp, pair.RefreshToken)
	return resp, nil
}

// RegisterRecruiter creates a new recruiter account.
func (h *Handler) RegisterRecruiter(
	ctx context.Context,
	req *connect.Request[authv1.RegisterRecruiterRequest],
) (*connect.Response[authv1.RegisterRecruiterResponse], error) {
	msg := req.Msg
	user, pair, err := h.svc.RegisterRecruiter(ctx, msg.GetEmail(), msg.GetPassword(), msg.GetFullName())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}
	resp := connect.NewResponse(&authv1.RegisterRecruiterResponse{
		User:   toUserInfo(user),
		Tokens: toAccessOnly(pair),
	})
	h.setRefreshCookie(resp, pair.RefreshToken)
	return resp, nil
}

// Login authenticates a user; refresh token is set as an httpOnly cookie.
func (h *Handler) Login(
	ctx context.Context,
	req *connect.Request[authv1.LoginRequest],
) (*connect.Response[authv1.LoginResponse], error) {
	user, pair, err := h.svc.Login(ctx, req.Msg.GetEmail(), req.Msg.GetPassword())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}
	resp := connect.NewResponse(&authv1.LoginResponse{
		User:   toUserInfo(user),
		Tokens: toAccessOnly(pair),
	})
	h.setRefreshCookie(resp, pair.RefreshToken)
	return resp, nil
}

// RefreshToken reads the refresh cookie and returns a new access token + rotated cookie.
func (h *Handler) RefreshToken(
	ctx context.Context,
	req *connect.Request[authv1.RefreshTokenRequest],
) (*connect.Response[authv1.RefreshTokenResponse], error) {
	rawToken, err := getRefreshCookie(req)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	pair, svcErr := h.svc.RefreshToken(ctx, rawToken)
	if svcErr != nil {
		return nil, apperr.ToConnect(svcErr)
	}
	resp := connect.NewResponse(&authv1.RefreshTokenResponse{
		Tokens: toAccessOnly(pair),
	})
	h.setRefreshCookie(resp, pair.RefreshToken)
	return resp, nil
}

// Logout invalidates the session and clears the refresh cookie.
func (h *Handler) Logout(
	ctx context.Context,
	req *connect.Request[authv1.LogoutRequest],
) (*connect.Response[authv1.LogoutResponse], error) {
	rawToken, _ := getRefreshCookie(req) // best-effort; Logout is idempotent
	if err := h.svc.Logout(ctx, rawToken); err != nil {
		return nil, apperr.ToConnect(err)
	}
	resp := connect.NewResponse(&authv1.LogoutResponse{})
	h.clearRefreshCookie(resp)
	return resp, nil
}

// ValidateToken verifies a JWT and returns its claims.
func (h *Handler) ValidateToken(
	ctx context.Context,
	req *connect.Request[authv1.ValidateTokenRequest],
) (*connect.Response[authv1.ValidateTokenResponse], error) {
	userID, role, err := h.svc.ValidateToken(ctx, req.Msg.GetAccessToken())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}
	protoRole, _ := authv1.UserRole_value[role]
	return connect.NewResponse(&authv1.ValidateTokenResponse{
		UserId: userID,
		Role:   authv1.UserRole(protoRole),
	}), nil
}

// GetCurrentUser returns the authenticated user's profile.
func (h *Handler) GetCurrentUser(
	ctx context.Context,
	_ *connect.Request[authv1.GetCurrentUserRequest],
) (*connect.Response[authv1.GetCurrentUserResponse], error) {
	user, err := h.svc.GetCurrentUser(ctx)
	if err != nil {
		return nil, apperr.ToConnect(err)
	}
	return connect.NewResponse(&authv1.GetCurrentUserResponse{
		User: toUserInfo(user),
	}), nil
}

// ---- cookie helpers ----

func (h *Handler) setRefreshCookie(resp connect.AnyResponse, token string) {
	c := http.Cookie{
		Name:     refreshCookieName,
		Value:    token,
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteStrictMode,
		Domain:   h.cookieDomain,
		Path:     "/",
		MaxAge:   int(h.refreshTTL.Seconds()),
	}
	resp.Header().Add("Set-Cookie", c.String())
}

func (h *Handler) clearRefreshCookie(resp connect.AnyResponse) {
	c := http.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteStrictMode,
		Domain:   h.cookieDomain,
		Path:     "/",
		MaxAge:   -1,
	}
	resp.Header().Add("Set-Cookie", c.String())
}

func getRefreshCookie(req connect.AnyRequest) (string, error) {
	for _, part := range strings.Split(req.Header().Get("Cookie"), ";") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, refreshCookieName+"=") {
			return strings.TrimPrefix(part, refreshCookieName+"="), nil
		}
	}
	return "", fmt.Errorf("refresh_token cookie missing")
}

// ---- mappers ----

func toUserInfo(u *domain.User) *authv1.UserInfo {
	protoRole, _ := authv1.UserRole_value[string(u.Role)]
	return &authv1.UserInfo{
		Id:        u.ID,
		Email:     u.Email,
		Role:      authv1.UserRole(protoRole),
		CreatedAt: timestamppb.New(u.CreatedAt),
	}
}

// toAccessOnly returns a TokenPair with only the access token populated.
// The refresh token is transmitted via httpOnly cookie, not the response body.
func toAccessOnly(p *service.TokenPair) *authv1.TokenPair {
	return &authv1.TokenPair{
		AccessToken: p.AccessToken,
		ExpiresAt:   timestamppb.New(p.ExpiresAt),
	}
}
