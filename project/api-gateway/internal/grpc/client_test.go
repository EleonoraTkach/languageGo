package grpc

import (
	"context"
	"errors"
	"testing"

	"api-gateway/internal/identity"
	"api-gateway/internal/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestMapGRPCError(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		wantErr error
	}{
		{
			name:    "nil error",
			err:     nil,
			wantErr: nil,
		},
		{
			name:    "invalid argument",
			err:     status.Error(codes.InvalidArgument, "invalid input"),
			wantErr: service.ErrInvalidArgument,
		},
		{
			name:    "resource exhausted",
			err:     status.Error(codes.ResourceExhausted, "budget exceeded"),
			wantErr: service.ErrBudgetExceeded,
		},
		{
			name:    "failed precondition",
			err:     status.Error(codes.FailedPrecondition, "budget exceeded"),
			wantErr: service.ErrBudgetExceeded,
		},
		{
			name:    "not found",
			err:     status.Error(codes.NotFound, "not found"),
			wantErr: service.ErrNotFound,
		},
		{
			name:    "deadline exceeded",
			err:     status.Error(codes.DeadlineExceeded, "deadline exceeded"),
			wantErr: service.ErrTimeout,
		},
		{
			name:    "canceled",
			err:     status.Error(codes.Canceled, "request canceled"),
			wantErr: service.ErrCanceled,
		},
		{
			name:    "internal",
			err:     status.Error(codes.Internal, "internal error"),
			wantErr: service.ErrInternal,
		},
		{
			name:    "unknown gRPC code",
			err:     status.Error(codes.PermissionDenied, "permission denied"),
			wantErr: service.ErrInternal,
		},
		{
			name:    "ordinary Go error",
			err:     errors.New("connection failed"),
			wantErr: service.ErrInternal,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mapGRPCError(tt.err)

			if tt.wantErr == nil {
				if got != nil {
					t.Fatalf("mapGRPCError() = %v, want nil", got)
				}
				return
			}

			if !errors.Is(got, tt.wantErr) {
				t.Errorf(
					"mapGRPCError() = %v, want error wrapping %v",
					got,
					tt.wantErr,
				)
			}
		})
	}
}

func TestWithUserMetadata(t *testing.T) {
	tests := []struct {
		name       string
		userID     int64
		withUserID bool
		wantValue  string
	}{
		{
			name:       "valid user ID",
			userID:     42,
			withUserID: true,
			wantValue:  "42",
		},
		{
			name:       "no user ID",
			withUserID: false,
		},
		{
			name:       "zero user ID",
			userID:     0,
			withUserID: true,
		},
		{
			name:       "negative user ID",
			userID:     -1,
			withUserID: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()

			if tt.withUserID {
				ctx = identity.WithUserID(ctx, tt.userID)
			}

			got := withUserMetadata(ctx)

			md, ok := metadata.FromOutgoingContext(got)
			if !ok {
				if tt.wantValue != "" {
					t.Fatal("expected outgoing metadata")
				}
				return
			}

			values := md.Get("x-user-id")

			if tt.wantValue == "" {
				if len(values) != 0 {
					t.Errorf("x-user-id = %v, want no metadata", values)
				}
				return
			}

			if len(values) != 1 {
				t.Fatalf("x-user-id values = %v, want one value", values)
			}

			if values[0] != tt.wantValue {
				t.Errorf("x-user-id = %q, want %q", values[0], tt.wantValue)
			}
		})
	}
}
