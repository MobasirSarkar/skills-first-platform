// Package logger provides a context-aware zap logger for all services.
// Every function in every service uses FromContext(ctx) — never a global logger.
package logger

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// contextKey is an unexported type to avoid collisions with other context keys.
type contextKey struct{}

// Level maps a string log level name to a zapcore.Level.
type Level = zapcore.Level

const (
	// DebugLevel enables verbose debug output.
	DebugLevel = zapcore.DebugLevel
	// InfoLevel is the default production log level.
	InfoLevel = zapcore.InfoLevel
	// WarnLevel logs warnings only.
	WarnLevel = zapcore.WarnLevel
	// ErrorLevel logs errors only.
	ErrorLevel = zapcore.ErrorLevel
)

// Config holds options for constructing the base logger.
type Config struct {
	// Level is the minimum log level. Defaults to InfoLevel.
	Level Level
	// Development enables debug mode (colored output, stack traces on WARN+).
	Development bool
	// ServiceName is added as a permanent field to every log entry.
	ServiceName string
}

// New builds a production-ready zap logger.
// In development mode it uses a human-friendly console encoder.
func New(cfg Config) (*zap.Logger, error) {
	var zapCfg zap.Config
	if cfg.Development {
		zapCfg = zap.NewDevelopmentConfig()
	} else {
		zapCfg = zap.NewProductionConfig()
	}

	zapCfg.Level = zap.NewAtomicLevelAt(cfg.Level)

	logger, err := zapCfg.Build(
		zap.AddCallerSkip(0),
		zap.AddStacktrace(zapcore.ErrorLevel),
	)
	if err != nil {
		return nil, fmt.Errorf("logger.New: build: %w", err)
	}

	if cfg.ServiceName != "" {
		logger = logger.With(zap.String("service", cfg.ServiceName))
	}

	return logger, nil
}

// IntoContext stores l in ctx and returns the updated context.
// Call this once per request (e.g. in a Connect interceptor) to make the
// request-scoped logger available throughout the call stack.
func IntoContext(ctx context.Context, l *zap.Logger) context.Context {
	return context.WithValue(ctx, contextKey{}, l)
}

// FromContext retrieves the logger stored by IntoContext.
// If no logger is found, it returns zap.NewNop() so callers never need to nil-check.
func FromContext(ctx context.Context) *zap.Logger {
	if l, ok := ctx.Value(contextKey{}).(*zap.Logger); ok && l != nil {
		return l
	}
	return zap.NewNop()
}

// With returns a copy of ctx with the logger enriched by the given fields.
// Equivalent to IntoContext(ctx, FromContext(ctx).With(fields...)).
func With(ctx context.Context, fields ...zap.Field) context.Context {
	return IntoContext(ctx, FromContext(ctx).With(fields...))
}
