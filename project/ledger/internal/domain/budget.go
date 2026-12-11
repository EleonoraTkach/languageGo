package domain

import (
	"fmt"
)

type Budget struct {
	Category string  `json:"category"`
	Limit    float64 `json:"limit"`
}

func (b Budget) Validate() error {
	if b.Limit <= 0 {
		return fmt.Errorf("%w: limit must be greater than 0", ErrInvalidArgument)
	}

	if b.Category == "" {
		return fmt.Errorf("%w: category must not be empty", ErrInvalidArgument)
	}

	return nil
}
