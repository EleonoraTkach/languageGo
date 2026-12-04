package grpc

import (
	"context"
	"strconv"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"ledger/internal/identity"
)

func AuthUnaryInterceptor(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user identity")
	}

	values := md.Get("x-user-id")
	if len(values) != 1 {
		return nil, status.Error(codes.Unauthenticated, "missing or invalid user identity")
	}

	userID, err := strconv.ParseInt(values[0], 10, 64)
	if err != nil || userID <= 0 {
		return nil, status.Error(codes.Unauthenticated, "invalid user identity")
	}

	ctx = identity.WithUserID(ctx, userID)

	return handler(ctx, req)
}
