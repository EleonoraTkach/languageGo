package auth

import (
	"context"
	"fmt"

	authv1 "auth/gen/auth/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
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
		return 0, fmt.Errorf("auth registration failed: %w", err)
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
		return "", fmt.Errorf("auth login failed: %w", err)
	}

	return response.GetAccessToken(), nil
}
