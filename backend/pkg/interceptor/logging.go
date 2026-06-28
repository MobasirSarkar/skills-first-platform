package interceptor

import (
	"context"
	"time"

	"connectrpc.com/connect"
	"github.com/skills-first/platform/pkg/logger"
	"go.uber.org/zap"
)

// Logger returns a Connect interceptor that:
//  1. Seeds a request-scoped zap logger into ctx with service+procedure fields.
//  2. Logs the result (status, latency) after the handler returns.
func Logger(serviceName string) connect.UnaryInterceptorFunc {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			start := time.Now()
			procedure := req.Spec().Procedure

			log := logger.FromContext(ctx).With(
				zap.String("service", serviceName),
				zap.String("procedure", procedure),
			)
			ctx = logger.IntoContext(ctx, log)

			resp, err := next(ctx, req)

			latency := time.Since(start)
			if err != nil {
				log.Error("rpc error",
					zap.Error(err),
					zap.Duration("latency", latency),
				)
			} else {
				log.Info("rpc ok",
					zap.Duration("latency", latency),
				)
			}
			return resp, err
		}
	})
}
