package interceptor

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"github.com/skills-first/platform/pkg/logger"
	"go.uber.org/zap"
)

// Recovery returns a Connect interceptor that catches panics, logs them,
// and converts them to a gRPC Internal error so clients get a proper status.
func Recovery() connect.UnaryInterceptorFunc {
	return connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (resp connect.AnyResponse, err error) {
			defer func() {
				if r := recover(); r != nil {
					logger.FromContext(ctx).Error("panic recovered",
						zap.String("panic", fmt.Sprintf("%v", r)),
						zap.String("procedure", req.Spec().Procedure),
					)
					err = connect.NewError(connect.CodeInternal, fmt.Errorf("internal server error"))
				}
			}()
			return next(ctx, req)
		}
	})
}
