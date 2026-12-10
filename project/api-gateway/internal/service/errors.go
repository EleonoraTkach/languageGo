package service

import "errors"

var (
	ErrInvalidArgument    = errors.New("invalid argument")
	ErrBudgetExceeded     = errors.New("budget exceeded")
	ErrNotFound           = errors.New("not found")
	ErrTimeout            = errors.New("request timeout")
	ErrCanceled           = errors.New("request canceled")
	ErrInternal           = errors.New("internal service error")
	ErrLoginAlreadyExists = errors.New("login already exists")
	ErrInvalidCredentials = errors.New("invalid login or password")
	ErrAuthUnavailable    = errors.New("auth service unavailable")
)
