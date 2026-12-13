package domain

import (
	"fmt"
	"time"
)

type Transaction struct {
	ID          int       `json:"id"`
	Amount      float64   `json:"amount"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	Date        time.Time `json:"date"`
}

func (t Transaction) Validate() error {
	if t.Amount <= 0 {
		return fmt.Errorf("%w: amount must be greater than 0", ErrInvalidArgument)
	}

	if t.Category == "" {
		return fmt.Errorf("%w: category must not be empty", ErrInvalidArgument)
	}

	if t.Date.IsZero() {
		return fmt.Errorf("%w: date must be in RFC3339 format (e.g. 2026-12-12T15:00:00Z)", ErrInvalidArgument)
	}

	return nil
}
