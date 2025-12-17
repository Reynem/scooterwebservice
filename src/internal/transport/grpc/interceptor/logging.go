package interceptor

import (
	"context"
	"scooterwebservice/pkg/logger"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func LoggingInterceptor(lg *logger.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {

		md, ok := metadata.FromIncomingContext(ctx)
		reqID := "-"
		if ok {
			if ids := md.Get("x-request-id"); len(ids) > 0 {
				reqID = ids[0]
			}
		}

		ctx = logger.WithRequestID(ctx, reqID)
		ctx = context.WithValue(ctx, logger.LoggerKey, lg)

		return handler(ctx, req)
	}
}
