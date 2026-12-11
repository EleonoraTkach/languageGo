package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	d "auth/internal/domain"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid login or password")
	ErrInvalidInput       = errors.New("invalid input")
)

type AuthService struct {
	users  d.UserRepository
	tokens *TokenManager
}

func NewAuthService(
	users d.UserRepository,
	tokens *TokenManager,
) *AuthService {
	return &AuthService{
		users:  users,
		tokens: tokens,
	}
}

func (s *AuthService) Register(
	ctx context.Context,
	login string,
	password string,
) (int64, error) {
	login = strings.TrimSpace(login)

	if len(login) < 3 {
		return 0, fmt.Errorf("%w: login must be at least 3 characters", ErrInvalidInput)
	}

	if len(login) > 50 {
		return 0, fmt.Errorf("%w: login must be at most 50 characters", ErrInvalidInput)
	}

	if len(password) < 8 {
		return 0, fmt.Errorf("%w: password must be at least 8 characters", ErrInvalidInput)
	}

	if len(password) > 72 {
		return 0, fmt.Errorf("%w: password must be at most 72 bytes", ErrInvalidInput)
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return 0, fmt.Errorf("hash password: %w", err)
	}

	user := &d.User{
		Login:        login,
		PasswordHash: string(passwordHash),
	}

	if err := s.users.CreateUser(ctx, user); err != nil {
		if errors.Is(err, d.ErrLoginAlreadyExists) {
			return 0, d.ErrLoginAlreadyExists
		}

		return 0, fmt.Errorf("register user: %w", err)
	}

	return user.ID, nil
}

func (s *AuthService) Login(
	ctx context.Context,
	login string,
	password string,
) (string, error) {
	user, err := s.VerifyPassword(ctx, login, password)
	if err != nil {
		return "", err
	}

	token, err := s.tokens.Generate(user.ID)
	if err != nil {
		return "", fmt.Errorf("generate access token: %w", err)
	}

	return token, nil
}

func (s *AuthService) VerifyPassword(
	ctx context.Context,
	login string,
	password string,
) (*d.User, error) {
	user, err := s.users.GetUserByLogin(
		ctx,
		strings.TrimSpace(login),
	)
	if err != nil {
		if errors.Is(err, d.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}

		return nil, fmt.Errorf("get user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	); err != nil {
		return nil, ErrInvalidCredentials
	}

	return user, nil
}
