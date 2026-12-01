package grpc

import (
	"context"

	authv1 "auth/gen/auth/v1"
	"auth/internal/service"
)

type Server struct {
	authv1.UnimplementedAuthServiceServer
	authService *service.AuthService
}

func NewServer(authService *service.AuthService) *Server {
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
		return nil, err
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
		return nil, err
	}

	return &authv1.LoginResponse{
		AccessToken: token,
	}, nil
}
