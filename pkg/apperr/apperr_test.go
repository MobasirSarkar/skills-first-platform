package apperr_test

import (
	"errors"
	"fmt"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skills-first/platform/pkg/apperr"
)

func TestNew(t *testing.T) {
	t.Parallel()

	err := apperr.New(apperr.CodeNotFound, "user not found")
	assert.Equal(t, apperr.CodeNotFound, err.Code)
	assert.Equal(t, "user not found", err.Message)
	assert.Nil(t, err.Cause)
}

func TestWrap(t *testing.T) {
	t.Parallel()

	cause := errors.New("pgx: no rows")
	err := apperr.Wrap(apperr.CodeNotFound, "user not found", cause)
	assert.Equal(t, cause, errors.Unwrap(err))
}

func TestError_Error(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		err     *apperr.Error
		wantSub string
	}{
		{
			name:    "without cause",
			err:     apperr.New(apperr.CodeNotFound, "not found"),
			wantSub: "NOT_FOUND",
		},
		{
			name:    "with cause",
			err:     apperr.Wrap(apperr.CodeInternal, "db error", errors.New("timeout")),
			wantSub: "timeout",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Contains(t, tt.err.Error(), tt.wantSub)
		})
	}
}

func TestError_Is_Sentinel(t *testing.T) {
	t.Parallel()

	wrapped := fmt.Errorf("repo: %w", apperr.ErrNotFound)
	assert.True(t, errors.Is(wrapped, apperr.ErrNotFound))
	assert.False(t, errors.Is(wrapped, apperr.ErrInternal))
}

func TestToConnect(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		err      error
		wantCode connect.Code
	}{
		{
			name:     "not found",
			err:      apperr.New(apperr.CodeNotFound, "not found"),
			wantCode: connect.CodeNotFound,
		},
		{
			name:     "already exists",
			err:      apperr.New(apperr.CodeAlreadyExists, "exists"),
			wantCode: connect.CodeAlreadyExists,
		},
		{
			name:     "invalid argument",
			err:      apperr.New(apperr.CodeInvalidArgument, "bad input"),
			wantCode: connect.CodeInvalidArgument,
		},
		{
			name:     "unauthenticated",
			err:      apperr.New(apperr.CodeUnauthenticated, "no auth"),
			wantCode: connect.CodeUnauthenticated,
		},
		{
			name:     "permission denied",
			err:      apperr.New(apperr.CodePermissionDenied, "forbidden"),
			wantCode: connect.CodePermissionDenied,
		},
		{
			name:     "internal",
			err:      apperr.New(apperr.CodeInternal, "boom"),
			wantCode: connect.CodeInternal,
		},
		{
			name:     "unavailable",
			err:      apperr.New(apperr.CodeUnavailable, "down"),
			wantCode: connect.CodeUnavailable,
		},
		{
			name:     "unknown error becomes internal",
			err:      errors.New("unexpected"),
			wantCode: connect.CodeInternal,
		},
		{
			name:     "wrapped domain error",
			err:      fmt.Errorf("service: %w", apperr.New(apperr.CodeNotFound, "missing")),
			wantCode: connect.CodeNotFound,
		},
		{
			name:     "existing connect error passes through",
			err:      connect.NewError(connect.CodeCanceled, errors.New("canceled")),
			wantCode: connect.CodeCanceled,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := apperr.ToConnect(tt.err)
			require.NotNil(t, got)
			assert.Equal(t, tt.wantCode, got.Code())
		})
	}
}

func TestToConnect_Nil(t *testing.T) {
	t.Parallel()
	assert.Nil(t, apperr.ToConnect(nil))
}
