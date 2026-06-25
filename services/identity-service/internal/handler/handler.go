// Package handler implements the ConnectRPC IdentityService handler.
package handler

import (
	"context"

	"connectrpc.com/connect"
	authv1 "github.com/skills-first/platform/gen/proto/go/auth/v1"
	"github.com/skills-first/platform/gen/proto/go/auth/v1/authv1connect"
	"github.com/skills-first/platform/pkg/apperr"
	"github.com/skills-first/platform/services/identity-service/internal/domain"
	"github.com/skills-first/platform/services/identity-service/internal/service"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Handler implements authv1connect.IdentityServiceHandler.
type Handler struct {
	authv1connect.UnimplementedIdentityServiceHandler
	svc *service.IdentityService
}

// New constructs a Handler that delegates to svc.
func New(svc *service.IdentityService) *Handler {
	return &Handler{svc: svc}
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
	return connect.NewResponse(&authv1.RegisterCandidateResponse{
		User:   toUserInfo(user),
		Tokens: toTokenPair(pair),
	}), nil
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
	return connect.NewResponse(&authv1.RegisterRecruiterResponse{
		User:   toUserInfo(user),
		Tokens: toTokenPair(pair),
	}), nil
}

// Login authenticates a user and returns a token pair.
func (h *Handler) Login(
	ctx context.Context,
	req *connect.Request[authv1.LoginRequest],
) (*connect.Response[authv1.LoginResponse], error) {
	user, pair, err := h.svc.Login(ctx, req.Msg.GetEmail(), req.Msg.GetPassword())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}
	return connect.NewResponse(&authv1.LoginResponse{
		User:   toUserInfo(user),
		Tokens: toTokenPair(pair),
	}), nil
}

// RefreshToken exchanges a valid refresh token for a new pair.
func (h *Handler) RefreshToken(
	ctx context.Context,
	req *connect.Request[authv1.RefreshTokenRequest],
) (*connect.Response[authv1.RefreshTokenResponse], error) {
	pair, err := h.svc.RefreshToken(ctx, req.Msg.GetRefreshToken())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}
	return connect.NewResponse(&authv1.RefreshTokenResponse{
		Tokens: toTokenPair(pair),
	}), nil
}

// Logout invalidates the given refresh token.
func (h *Handler) Logout(
	ctx context.Context,
	req *connect.Request[authv1.LogoutRequest],
) (*connect.Response[authv1.LogoutResponse], error) {
	if err := h.svc.Logout(ctx, req.Msg.GetRefreshToken()); err != nil {
		return nil, apperr.ToConnect(err)
	}
	return connect.NewResponse(&authv1.LogoutResponse{}), nil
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

func toTokenPair(p *service.TokenPair) *authv1.TokenPair {
	return &authv1.TokenPair{
		AccessToken:  p.AccessToken,
		RefreshToken: p.RefreshToken,
		ExpiresAt:    timestamppb.New(p.ExpiresAt),
	}
}
