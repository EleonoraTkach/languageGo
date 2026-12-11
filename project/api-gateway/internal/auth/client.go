package auth

import (
	"context"
	"fmt"

	"api-gateway/internal/service"
	authv1 "auth/gen/auth/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type Client struct {
	conn   *grpc.ClientConn
	client authv1.AuthServiceClient
}

func NewClient(target string) (*Client, error) {
	conn, err := grpc.NewClient(
		target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create auth gRPC connection: %w", err)
	}

	return &Client{
		conn:   conn,
		client: authv1.NewAuthServiceClient(conn),
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

type mappedError struct {
	kind    error
	message string
}

func (e *mappedError) Error() string {
	return e.message
}

func (e *mappedError) Unwrap() error {
	return e.kind
}

func mapAuthError(err error) error {
	if err == nil {
		return nil
	}

	st, ok := status.FromError(err)
	if !ok {
		return fmt.Errorf("%w: %v", service.ErrInternal, err)
	}

	var serviceErr error

	switch st.Code() {
	case codes.AlreadyExists:
		serviceErr = service.ErrLoginAlreadyExists

	case codes.InvalidArgument:
		serviceErr = service.ErrInvalidArgument

	case codes.Unauthenticated:
		serviceErr = service.ErrInvalidCredentials

	case codes.DeadlineExceeded:
		serviceErr = service.ErrTimeout

	case codes.Unavailable:
		serviceErr = service.ErrAuthUnavailable

	default:
		serviceErr = service.ErrInternal
	}

	return &mappedError{
		kind:    serviceErr,
		message: st.Message(),
	}
}

func (c *Client) Register(
	ctx context.Context,
	login string,
	password string,
) (int64, error) {
	response, err := c.client.Register(ctx, &authv1.RegisterRequest{
		Login:    login,
		Password: password,
	})
	if err != nil {
		return 0, mapAuthError(err)
	}

	return response.GetUserId(), nil
}

func (c *Client) Login(
	ctx context.Context,
	login string,
	password string,
) (string, error) {
	response, err := c.client.Login(ctx, &authv1.LoginRequest{
		Login:    login,
		Password: password,
	})
	if err != nil {
		return "", mapAuthError(err)
	}

	return response.GetAccessToken(), nil
}

var _ service.Auth = (*Client)(nil)
