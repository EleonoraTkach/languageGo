package domain

import "context"

type UserRepository interface {
	CreateUser(ctx context.Context, user *User) error
	GetUserByLogin(ctx context.Context, login string) (*User, error)
}
