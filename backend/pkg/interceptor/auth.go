package interceptor

import (
	"context"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/golang-jwt/jwt/v5"
	"github.com/skills-first/platform/pkg/apperr"
)

type contextKeyUserID struct{}
type contextKeyUserRole struct{}

// UserIDFromContext returns the authenticated user's ID.
// Returns empty string when the request is unauthenticated.
func UserIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(contextKeyUserID{}).(string)
	return v
}

// UserRoleFromContext returns the authenticated user's role claim.
// Returns empty string when the request is unauthenticated.
func UserRoleFromContext(ctx context.Context) string {
	v, _ := ctx.Value(contextKeyUserRole{}).(string)
	return v
}

// AuthClaims are the JWT payload fields.
type AuthClaims struct {
	jwt.RegisteredClaims
	UserID string `json:"uid"`
	Role   string `json:"role"`
}

// AuthConfig configures the JWT auth interceptor.
type AuthConfig struct {
	// Secret is the HMAC-SHA256 signing key. Required.
	Secret []byte
	// SkipProcedures lists gRPC procedure paths that bypass auth
	// (e.g. "/skills.auth.v1.IdentityService/Login").
	SkipProcedures []string
}

// Auth returns a Connect interceptor that validates Bearer JWT tokens.
// Requests whose procedure path is in cfg.SkipProcedures pass unauthenticated.
// Successfully validated claims are stored in the ctx for downstream handlers.
func Auth(cfg AuthConfig) connect.UnaryInterceptorFunc {
	skip := make(map[string]bool, len(cfg.SkipProcedures))
	for _, p := range cfg.SkipProcedures {
		skip[p] = true
	}

	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if skip[req.Spec().Procedure] {
				return next(ctx, req)
			}

			token, err := extractBearer(req.Header().Get("Authorization"))
			if err != nil {
				return nil, apperr.ToConnect(apperr.ErrUnauth)
			}

			claims, err := validateToken(token, cfg.Secret)
			if err != nil {
				return nil, apperr.ToConnect(apperr.ErrUnauth)
			}

			ctx = context.WithValue(ctx, contextKeyUserID{}, claims.UserID)
			ctx = context.WithValue(ctx, contextKeyUserRole{}, claims.Role)
			return next(ctx, req)
		}
	})
}

// ParseToken validates a JWT and returns its claims.
// Exported for services that need to validate tokens directly (e.g. identity service).
func ParseToken(tokenStr string, secret []byte) (*AuthClaims, error) {
	return validateToken(tokenStr, secret)
}

// IssueToken creates a signed JWT for userID+role with the given expiry.
func IssueToken(userID, role string, expiry time.Duration, secret []byte) (string, error) {
	claims := AuthClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
		UserID: userID,
		Role:   role,
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
}

func extractBearer(header string) (string, error) {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return "", connect.NewError(connect.CodeUnauthenticated, nil)
	}
	token := strings.TrimPrefix(header, prefix)
	if token == "" {
		return "", connect.NewError(connect.CodeUnauthenticated, nil)
	}
	return token, nil
}

func validateToken(tokenStr string, secret []byte) (*AuthClaims, error) {
	claims := &AuthClaims{}
	_, err := jwt.ParseWithClaims(tokenStr, claims, func(_ *jwt.Token) (any, error) {
		return secret, nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil {
		return nil, err
	}
	return claims, nil
}
