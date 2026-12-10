package service

import (
	"context"

	d "auth/internal/domain"
)

type Auth interface {
	Register(
		ctx context.Context,
		login string,
		password string,
	) (int64, error)

	Login(
		ctx context.Context,
		login string,
		password string,
	) (string, error)

	VerifyPassword(
		ctx context.Context,
		login string,
		password string,
	) (*d.User, error)
}
