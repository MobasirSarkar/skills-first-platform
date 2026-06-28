package interceptor_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/skills-first/platform/pkg/interceptor"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---- helpers ----

type fakeReq struct {
	connect.AnyRequest
	procedure     string
	authorization string
}

func (f *fakeReq) Spec() connect.Spec               { return connect.Spec{Procedure: f.procedure} }
func (f *fakeReq) Header() http.Header               { return http.Header{"Authorization": {f.authorization}} }
func (f *fakeReq) Any() any                          { return nil }
func (f *fakeReq) Msg() any                          { return nil }
func (f *fakeReq) SetHeader(_ string, _ string)      {}
func (f *fakeReq) AddHeader(_ string, _ string)      {}

type noopResp struct{ connect.AnyResponse }

func noop(_ context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
	return &noopResp{}, nil
}

func failWith(err error) connect.UnaryFunc {
	return func(_ context.Context, _ connect.AnyRequest) (connect.AnyResponse, error) {
		return nil, err
	}
}

func panicWith(val any) connect.UnaryFunc {
	return func(_ context.Context, _ connect.AnyRequest) (connect.AnyResponse, error) {
		panic(val)
	}
}

// ---- Auth interceptor ----

const testSecret = "super-secret-test-key-at-least-32-chars"

func TestAuth_SkipProcedure(t *testing.T) {
	t.Parallel()
	inter := interceptor.Auth(interceptor.AuthConfig{
		Secret:         []byte(testSecret),
		SkipProcedures: []string{"/auth.v1/Login"},
	})

	req := &fakeReq{procedure: "/auth.v1/Login"}
	resp, err := inter(noop)(context.Background(), req)
	require.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestAuth_MissingBearerToken(t *testing.T) {
	t.Parallel()
	inter := interceptor.Auth(interceptor.AuthConfig{Secret: []byte(testSecret)})

	req := &fakeReq{procedure: "/skills.v1/DoThing"}
	_, err := inter(noop)(context.Background(), req)
	require.Error(t, err)

	var connectErr *connect.Error
	require.ErrorAs(t, err, &connectErr)
	assert.Equal(t, connect.CodeUnauthenticated, connectErr.Code())
}

func TestAuth_InvalidToken(t *testing.T) {
	t.Parallel()
	inter := interceptor.Auth(interceptor.AuthConfig{Secret: []byte(testSecret)})

	req := &fakeReq{procedure: "/skills.v1/DoThing", authorization: "Bearer not-a-valid-jwt"}
	_, err := inter(noop)(context.Background(), req)
	require.Error(t, err)

	var connectErr *connect.Error
	require.ErrorAs(t, err, &connectErr)
	assert.Equal(t, connect.CodeUnauthenticated, connectErr.Code())
}

func TestAuth_ValidToken_InjectsContext(t *testing.T) {
	t.Parallel()

	token, err := interceptor.IssueToken("user-123", "candidate", 5*time.Minute, []byte(testSecret))
	require.NoError(t, err)

	var capturedCtx context.Context
	capture := func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		capturedCtx = ctx
		return &noopResp{}, nil
	}

	inter := interceptor.Auth(interceptor.AuthConfig{Secret: []byte(testSecret)})
	req := &fakeReq{procedure: "/skills.v1/DoThing", authorization: "Bearer " + token}
	_, err = inter(capture)(context.Background(), req)
	require.NoError(t, err)

	assert.Equal(t, "user-123", interceptor.UserIDFromContext(capturedCtx))
	assert.Equal(t, "candidate", interceptor.UserRoleFromContext(capturedCtx))
}

func TestAuth_ExpiredToken(t *testing.T) {
	t.Parallel()
	// Issue a token that expires in the past (negative duration).
	token, err := interceptor.IssueToken("u1", "role", -1*time.Second, []byte(testSecret))
	require.NoError(t, err)

	inter := interceptor.Auth(interceptor.AuthConfig{Secret: []byte(testSecret)})
	req := &fakeReq{procedure: "/skills.v1/DoThing", authorization: "Bearer " + token}
	_, err = inter(noop)(context.Background(), req)
	require.Error(t, err)

	var connectErr *connect.Error
	require.ErrorAs(t, err, &connectErr)
	assert.Equal(t, connect.CodeUnauthenticated, connectErr.Code())
}

func TestAuth_WrongSecret(t *testing.T) {
	t.Parallel()
	token, err := interceptor.IssueToken("u1", "role", 5*time.Minute, []byte("wrong-secret-xxxxx"))
	require.NoError(t, err)

	inter := interceptor.Auth(interceptor.AuthConfig{Secret: []byte(testSecret)})
	req := &fakeReq{procedure: "/skills.v1/DoThing", authorization: "Bearer " + token}
	_, err = inter(noop)(context.Background(), req)
	require.Error(t, err)

	var connectErr *connect.Error
	require.ErrorAs(t, err, &connectErr)
	assert.Equal(t, connect.CodeUnauthenticated, connectErr.Code())
}

func TestIssueToken_ValidFields(t *testing.T) {
	t.Parallel()
	tok, err := interceptor.IssueToken("uid-1", "recruiter", time.Hour, []byte(testSecret))
	require.NoError(t, err)
	assert.NotEmpty(t, tok)
}

func TestUserIDFromContext_Empty(t *testing.T) {
	t.Parallel()
	assert.Empty(t, interceptor.UserIDFromContext(context.Background()))
}

func TestUserRoleFromContext_Empty(t *testing.T) {
	t.Parallel()
	assert.Empty(t, interceptor.UserRoleFromContext(context.Background()))
}

// ---- Recovery interceptor ----

func TestRecovery_NoPanic(t *testing.T) {
	t.Parallel()
	inter := interceptor.Recovery()
	req := &fakeReq{procedure: "/svc/Method"}
	resp, err := inter(noop)(context.Background(), req)
	require.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestRecovery_PanicConvertsToInternalError(t *testing.T) {
	t.Parallel()
	inter := interceptor.Recovery()
	req := &fakeReq{procedure: "/svc/Method"}
	_, err := inter(panicWith("boom"))(context.Background(), req)
	require.Error(t, err)

	var connectErr *connect.Error
	require.ErrorAs(t, err, &connectErr)
	assert.Equal(t, connect.CodeInternal, connectErr.Code())
}

func TestRecovery_PanicWithError(t *testing.T) {
	t.Parallel()
	inter := interceptor.Recovery()
	req := &fakeReq{procedure: "/svc/Method"}
	_, err := inter(panicWith(errors.New("database gone")))(context.Background(), req)
	require.Error(t, err)

	var connectErr *connect.Error
	require.ErrorAs(t, err, &connectErr)
	assert.Equal(t, connect.CodeInternal, connectErr.Code())
}

func TestRecovery_PropagatesNormalErrors(t *testing.T) {
	t.Parallel()
	sentinel := connect.NewError(connect.CodeNotFound, fmt.Errorf("not found"))
	inter := interceptor.Recovery()
	req := &fakeReq{procedure: "/svc/Method"}
	_, err := inter(failWith(sentinel))(context.Background(), req)
	require.Error(t, err)

	var connectErr *connect.Error
	require.ErrorAs(t, err, &connectErr)
	assert.Equal(t, connect.CodeNotFound, connectErr.Code())
}

// ---- OTel interceptor ----

func TestOTel_NoPanic(t *testing.T) {
	t.Parallel()
	inter := interceptor.OTel()
	req := &fakeReq{procedure: "/svc/Method"}
	resp, err := inter(noop)(context.Background(), req)
	require.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestOTel_PropagatesErrors(t *testing.T) {
	t.Parallel()
	sentinel := errors.New("downstream failed")
	inter := interceptor.OTel()
	req := &fakeReq{procedure: "/svc/Method"}
	_, err := inter(failWith(sentinel))(context.Background(), req)
	require.Error(t, err)
	assert.Equal(t, sentinel, err)
}

// ---- Logger interceptor ----

func TestLogger_NoPanic(t *testing.T) {
	t.Parallel()
	inter := interceptor.Logger("test-service")
	req := &fakeReq{procedure: "/svc/Method"}
	resp, err := inter(noop)(context.Background(), req)
	require.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestLogger_PropagatesErrors(t *testing.T) {
	t.Parallel()
	sentinel := errors.New("handler error")
	inter := interceptor.Logger("test-service")
	req := &fakeReq{procedure: "/svc/Method"}
	_, err := inter(failWith(sentinel))(context.Background(), req)
	require.Error(t, err)
	assert.Equal(t, sentinel, err)
}
