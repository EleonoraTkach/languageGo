package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	d "auth/internal/domain"

	"github.com/jackc/pgx/v5/pgconn"
)

type Storage struct {
	db *sql.DB
}

func NewStorage(db *sql.DB) *Storage {
	return &Storage{db: db}
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) &&
		pgErr.Code == "23505"
}

func (s *Storage) CreateUser(
	ctx context.Context,
	user *d.User,
) error {
	if user == nil {
		return fmt.Errorf("create user: user is nil")
	}

	query := `
		INSERT INTO users (login, password_hash)
		VALUES ($1, $2)
		RETURNING id, created_at
	`

	err := s.db.QueryRowContext(
		ctx,
		query,
		user.Login,
		user.PasswordHash,
	).Scan(
		&user.ID,
		&user.CreatedAt,
	)

	if err != nil {
		if isUniqueViolation(err) {
			return d.ErrLoginAlreadyExists
		}

		return fmt.Errorf("create user: %w", err)
	}

	return nil
}

func (s *Storage) GetUserByLogin(
	ctx context.Context,
	login string,
) (*d.User, error) {
	query := `
		SELECT id, login, password_hash, created_at
		FROM users
		WHERE login = $1
	`

	var user d.User

	err := s.db.QueryRowContext(
		ctx,
		query,
		login,
	).Scan(
		&user.ID,
		&user.Login,
		&user.PasswordHash,
		&user.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, d.ErrUserNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get user by login: %w", err)
	}

	return &user, nil
}
