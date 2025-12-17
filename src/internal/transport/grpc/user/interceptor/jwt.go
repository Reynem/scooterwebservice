package interceptor

import (
	"context"
	"log"
	"scooterwebservice/internal/services/user/jwt"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type contextKey string

const UserIDKey contextKey = "userID"

func JWTUnaryInterceptor(jwtManager *jwt.JWTManager) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler,
	) (interface{}, error) {

		log.Printf("[DEBUG] Interceptor triggered for method: %s", info.FullMethod)

		method := strings.ToLower(info.FullMethod)
		if strings.Contains(method, "register") ||
			strings.Contains(method, "login") ||
			strings.Contains(method, "validatetoken") {
			return handler(ctx, req)
		}

		meta, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "metadata not found")
		}

		authHeader := meta.Get("authorization")
		if len(authHeader) == 0 {
			log.Printf("[DEBUG] Cant find auth header %s", info.FullMethod)
			return nil, status.Error(codes.Unauthenticated, "authorization header is missing")
		}

		token := strings.TrimPrefix(authHeader[0], "Bearer ")
		userID, err := jwtManager.Verify(token)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "invalid token")
		}

		newCtx := context.WithValue(ctx, UserIDKey, userID)
		return handler(newCtx, req)
	}
}
