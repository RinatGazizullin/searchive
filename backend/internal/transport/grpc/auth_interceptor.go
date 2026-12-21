package grpc

import (
	"context"
	"crypto/subtle"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const bearerPrefix = "bearer "

func NewWorkerAuthInterceptor(expectedToken string) grpc.UnaryServerInterceptor {
	expectedBytes := []byte(expectedToken)
	return func(
		ctx context.Context,
		req any,
		_ *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		if len(expectedBytes) == 0 {
			return nil, status.Error(codes.Unauthenticated, "worker authentication token is not configured")
		}
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}
		values := md.Get("authorization")
		if len(values) == 0 {
			return nil, status.Error(codes.Unauthenticated, "missing authorization header")
		}
		raw := strings.TrimSpace(values[0])
		if len(raw) <= len(bearerPrefix) || !strings.EqualFold(raw[:len(bearerPrefix)], bearerPrefix) {
			return nil, status.Error(codes.Unauthenticated, "invalid authorization scheme")
		}
		provided := strings.TrimSpace(raw[len(bearerPrefix):])
		if subtle.ConstantTimeCompare([]byte(provided), expectedBytes) != 1 {
			return nil, status.Error(codes.Unauthenticated, "invalid worker token")
		}
		return handler(ctx, req)
	}
}
