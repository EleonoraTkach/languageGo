package service

import "context"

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
}
