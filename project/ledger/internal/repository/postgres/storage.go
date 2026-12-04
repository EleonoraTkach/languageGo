package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	d "ledger/internal/domain"
	"ledger/internal/identity"
)

type Storage struct {
	db *sql.DB
}

func NewStorage(database *sql.DB) *Storage {
	return &Storage{
		db: database,
	}
}

func getUserID(ctx context.Context) (int64, error) {
	userID, ok := identity.UserIDFromContext(ctx)
	if !ok {
		return 0, errors.New("user identity is missing from context")
	}

	return userID, nil
}

/* Бюджеты */

func (s *Storage) SetBudget(
	ctx context.Context,
	b d.Budget,
) error {
	userID, err := getUserID(ctx)
	if err != nil {
		return err
	}

	_, err = s.db.ExecContext(
		ctx,
		`INSERT INTO budgets(user_id, category, limit_amount)
		 VALUES($1, $2, $3)
		 ON CONFLICT(user_id, category)
		 DO UPDATE SET limit_amount = EXCLUDED.limit_amount`,
		userID,
		b.Category,
		b.Limit,
	)

	if err != nil {
		return fmt.Errorf("failed to set budget: %w", err)
	}

	return nil
}

func (s *Storage) GetBudgetByCategory(
	ctx context.Context,
	category string,
) (d.Budget, error) {
	userID, err := getUserID(ctx)
	if err != nil {
		return d.Budget{}, err
	}

	var b d.Budget

	err = s.db.QueryRowContext(
		ctx,
		`SELECT category, limit_amount
		 FROM budgets
		 WHERE user_id = $1 AND category = $2`,
		userID,
		category,
	).Scan(&b.Category, &b.Limit)

	if errors.Is(err, sql.ErrNoRows) {
		return d.Budget{}, d.ErrBudgetNotFound
	}

	if err != nil {
		return d.Budget{}, fmt.Errorf("failed to get budget: %w", err)
	}

	return b, nil
}

func (s *Storage) ListBudgets(
	ctx context.Context,
) ([]d.Budget, error) {
	userID, err := getUserID(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(
		ctx,
		`SELECT category, limit_amount
		 FROM budgets
		 WHERE user_id = $1
		 ORDER BY category`,
		userID,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to list budgets: %w", err)
	}
	defer rows.Close()

	var budgets []d.Budget

	for rows.Next() {
		var b d.Budget

		if err := rows.Scan(&b.Category, &b.Limit); err != nil {
			return nil, fmt.Errorf("failed to scan budget: %w", err)
		}

		budgets = append(budgets, b)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate budgets: %w", err)
	}

	return budgets, nil
}

/* Транзакции */

func (s *Storage) AddTransaction(
	ctx context.Context,
	tx d.Transaction,
) (d.Transaction, error) {
	userID, err := getUserID(ctx)
	if err != nil {
		return d.Transaction{}, err
	}

	err = s.db.QueryRowContext(
		ctx,
		`INSERT INTO expenses(user_id, amount, category, description, date)
		 VALUES($1, $2, $3, $4, $5)
		 RETURNING id`,
		userID,
		tx.Amount,
		tx.Category,
		tx.Description,
		tx.Date,
	).Scan(&tx.ID)

	if err != nil {
		return d.Transaction{}, fmt.Errorf("failed to add transaction: %w", err)
	}

	return tx, nil
}

func (s *Storage) ListTransactions(
	ctx context.Context,
) ([]d.Transaction, error) {
	userID, err := getUserID(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(
		ctx,
		`SELECT id, amount, category, description, date
		 FROM expenses
		 WHERE user_id = $1
		 ORDER BY date DESC, id DESC`,
		userID,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to list transactions: %w", err)
	}
	defer rows.Close()

	var transactions []d.Transaction

	for rows.Next() {
		var tx d.Transaction

		if err := rows.Scan(
			&tx.ID,
			&tx.Amount,
			&tx.Category,
			&tx.Description,
			&tx.Date,
		); err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}

		transactions = append(transactions, tx)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate transactions: %w", err)
	}

	return transactions, nil
}

func (s *Storage) GetSpentByCategory(
	ctx context.Context,
	category string,
) (float64, error) {
	userID, err := getUserID(ctx)
	if err != nil {
		return 0, err
	}

	var spent float64

	err = s.db.QueryRowContext(
		ctx,
		`SELECT COALESCE(SUM(amount), 0)
		 FROM expenses
		 WHERE user_id = $1 AND category = $2`,
		userID,
		category,
	).Scan(&spent)

	if err != nil {
		return 0, fmt.Errorf("failed to calculate expenses: %w", err)
	}

	return spent, nil
}

func (s *Storage) GetSpentByAllCategories(
	ctx context.Context,
) (map[string]float64, error) {
	userID, err := getUserID(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(
		ctx,
		`SELECT category, COALESCE(SUM(amount), 0)
		 FROM expenses
		 WHERE user_id = $1
		 GROUP BY category`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to get expenses by categories: %w",
			err,
		)
	}
	defer rows.Close()

	spent := make(map[string]float64)

	for rows.Next() {
		var category string
		var amount float64

		if err := rows.Scan(&category, &amount); err != nil {
			return nil, fmt.Errorf(
				"failed to scan category expenses: %w",
				err,
			)
		}

		spent[category] = amount
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"failed to iterate category expenses: %w",
			err,
		)
	}

	return spent, nil
}

func (s *Storage) GetCategories(
	ctx context.Context,
) ([]string, error) {
	userID, err := getUserID(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(
		ctx,
		`SELECT DISTINCT category
		 FROM expenses
		 WHERE user_id = $1
		 ORDER BY category`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get categories: %w", err)
	}
	defer rows.Close()

	var categories []string

	for rows.Next() {
		var category string

		if err := rows.Scan(&category); err != nil {
			return nil, fmt.Errorf("failed to scan category: %w", err)
		}

		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate categories: %w", err)
	}

	return categories, nil
}

func (s *Storage) GetSpentByCategoryAndPeriod(
	ctx context.Context,
	category string,
	from time.Time,
	to time.Time,
) (float64, error) {
	userID, err := getUserID(ctx)
	if err != nil {
		return 0, err
	}

	var spent float64

	err = s.db.QueryRowContext(
		ctx,
		`SELECT COALESCE(SUM(amount), 0)
		 FROM expenses
		 WHERE user_id = $1
		   AND category = $2
		   AND date >= $3
		   AND date < $4`,
		userID,
		category,
		from,
		to.AddDate(0, 0, 1),
	).Scan(&spent)

	if err != nil {
		return 0, fmt.Errorf(
			"failed to calculate expenses for category %q: %w",
			category,
			err,
		)
	}

	return spent, nil
}
