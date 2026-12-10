package auth

import (
	"errors"
	"testing"

	"api-gateway/internal/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestMapAuthError(t *testing.T) {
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
			name:    "already exists",
			err:     status.Error(codes.AlreadyExists, "login already exists"),
			wantErr: service.ErrLoginAlreadyExists,
		},
		{
			name:    "invalid argument",
			err:     status.Error(codes.InvalidArgument, "invalid input"),
			wantErr: service.ErrInvalidArgument,
		},
		{
			name:    "unauthenticated",
			err:     status.Error(codes.Unauthenticated, "invalid credentials"),
			wantErr: service.ErrInvalidCredentials,
		},
		{
			name:    "deadline exceeded",
			err:     status.Error(codes.DeadlineExceeded, "deadline exceeded"),
			wantErr: service.ErrTimeout,
		},
		{
			name:    "unavailable",
			err:     status.Error(codes.Unavailable, "auth unavailable"),
			wantErr: service.ErrAuthUnavailable,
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
			got := mapAuthError(tt.err)

			if tt.wantErr == nil {
				if got != nil {
					t.Fatalf("mapAuthError() = %v, want nil", got)
				}
				return
			}

			if !errors.Is(got, tt.wantErr) {
				t.Errorf("mapAuthError() = %v, want error wrapping %v", got, tt.wantErr)
			}
		})
	}
}
