// Package apperr defines typed domain errors and maps them to ConnectRPC status codes.
// Services return *Error from domain / service / repository layers; handlers call
// ToConnect to translate before returning to callers.
package apperr

import (
	"errors"
	"fmt"

	"connectrpc.com/connect"
)

// Code is a machine-readable error classification.
type Code string

const (
	// CodeNotFound means the requested resource does not exist.
	CodeNotFound Code = "NOT_FOUND"
	// CodeAlreadyExists means the resource the caller tried to create already exists.
	CodeAlreadyExists Code = "ALREADY_EXISTS"
	// CodeInvalidArgument means the request contains invalid field values.
	CodeInvalidArgument Code = "INVALID_ARGUMENT"
	// CodeUnauthenticated means the request lacks valid authentication credentials.
	CodeUnauthenticated Code = "UNAUTHENTICATED"
	// CodePermissionDenied means the caller is authenticated but lacks authorization.
	CodePermissionDenied Code = "PERMISSION_DENIED"
	// CodeInternal means an unexpected server-side error occurred.
	CodeInternal Code = "INTERNAL"
	// CodeUnavailable means the service or a dependency is temporarily unreachable.
	CodeUnavailable Code = "UNAVAILABLE"
)

// Error is a domain-level error with a typed code and an optional cause chain.
type Error struct {
	// Code classifies the error for mapping to transport-layer codes.
	Code Code
	// Message is a human-readable description safe to surface to callers.
	Message string
	// Cause is the underlying error, if any.
	Cause error
}

func (e *Error) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap implements the errors.Unwrap interface for errors.Is / errors.As traversal.
func (e *Error) Unwrap() error { return e.Cause }

// New constructs a domain Error without a wrapped cause.
func New(code Code, message string) *Error {
	return &Error{Code: code, Message: message}
}

// Wrap constructs a domain Error wrapping an existing error.
func Wrap(code Code, message string, cause error) *Error {
	return &Error{Code: code, Message: message, Cause: cause}
}

// Is implements errors.Is, matching on Code so callers can do errors.Is(err, ErrNotFound).
func (e *Error) Is(target error) bool {
	var t *Error
	if !errors.As(target, &t) {
		return false
	}
	return e.Code == t.Code
}

// Sentinel errors for use with errors.Is.
var (
	ErrNotFound      = New(CodeNotFound, "not found")
	ErrAlreadyExists = New(CodeAlreadyExists, "already exists")
	ErrInvalidArg    = New(CodeInvalidArgument, "invalid argument")
	ErrUnauth        = New(CodeUnauthenticated, "unauthenticated")
	ErrForbidden     = New(CodePermissionDenied, "permission denied")
	ErrInternal      = New(CodeInternal, "internal error")
	ErrUnavailable   = New(CodeUnavailable, "service unavailable")
)

// codeToConnect maps domain codes to ConnectRPC error codes.
var codeToConnect = map[Code]connect.Code{
	CodeNotFound:        connect.CodeNotFound,
	CodeAlreadyExists:   connect.CodeAlreadyExists,
	CodeInvalidArgument: connect.CodeInvalidArgument,
	CodeUnauthenticated: connect.CodeUnauthenticated,
	CodePermissionDenied: connect.CodePermissionDenied,
	CodeInternal:        connect.CodeInternal,
	CodeUnavailable:     connect.CodeUnavailable,
}

// ToConnect translates any error to a *connect.Error.
// If err is already a *connect.Error, it is returned as-is.
// If err wraps a domain *Error, the domain code is mapped to a Connect code.
// All other errors are wrapped as CodeInternal.
func ToConnect(err error) *connect.Error {
	if err == nil {
		return nil
	}

	// Already a connect error — return unchanged.
	var connErr *connect.Error
	if errors.As(err, &connErr) {
		return connErr
	}

	// Domain error — map to Connect code.
	var appErr *Error
	if errors.As(err, &appErr) {
		code, ok := codeToConnect[appErr.Code]
		if !ok {
			code = connect.CodeInternal
		}
		return connect.NewError(code, fmt.Errorf("%s", appErr.Message))
	}

	// Unknown error — internal.
	return connect.NewError(connect.CodeInternal, errors.New("internal error"))
}
