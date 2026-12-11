package grpc

import (
	"context"
	"errors"

	authv1 "auth/gen/auth/v1"
	d "auth/internal/domain"
	"auth/internal/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	authv1.UnimplementedAuthServiceServer
	authService service.Auth
}

func NewServer(authService service.Auth) *Server {
	return &Server{
		authService: authService,
	}
}

func (s *Server) Register(
	ctx context.Context,
	req *authv1.RegisterRequest,
) (*authv1.RegisterResponse, error) {
	userID, err := s.authService.Register(
		ctx,
		req.GetLogin(),
		req.GetPassword(),
	)
	if err != nil {
		return nil, mapAuthError(err)
	}

	return &authv1.RegisterResponse{
		UserId: userID,
	}, nil
}

func (s *Server) Login(
	ctx context.Context,
	req *authv1.LoginRequest,
) (*authv1.LoginResponse, error) {
	token, err := s.authService.Login(
		ctx,
		req.GetLogin(),
		req.GetPassword(),
	)
	if err != nil {
		return nil, mapAuthError(err)
	}

	return &authv1.LoginResponse{
		AccessToken: token,
	}, nil
}

func mapAuthError(err error) error {
	switch {
	case errors.Is(err, d.ErrLoginAlreadyExists):
		return status.Error(
			codes.AlreadyExists,
			"login already exists",
		)

	case errors.Is(err, service.ErrInvalidCredentials):
		return status.Error(
			codes.Unauthenticated,
			"invalid login or password",
		)

	case errors.Is(err, service.ErrInvalidInput):
		return status.Error(
			codes.InvalidArgument,
			err.Error(),
		)

	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(
			codes.DeadlineExceeded,
			"request timeout",
		)

	case errors.Is(err, context.Canceled):
		return status.Error(
			codes.Canceled,
			"request canceled",
		)

	default:
		return status.Error(
			codes.Internal,
			"internal auth error",
		)
	}
}
