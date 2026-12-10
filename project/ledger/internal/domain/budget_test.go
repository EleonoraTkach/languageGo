package domain

import (
	"testing"
)

func TestBudgetValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		budget  Budget
		wantErr bool
	}{
		{
			name: "valid budget",
			budget: Budget{
				Category: "mashrooms",
				Limit:    5000,
			},
			wantErr: false,
		},
		{
			name: "zero limit",
			budget: Budget{
				Category: "mashrooms",
				Limit:    0,
			},
			wantErr: true,
		},
		{
			name: "negative limit",
			budget: Budget{
				Category: "mashrooms",
				Limit:    -1,
			},
			wantErr: true,
		},
		{
			name: "empty category",
			budget: Budget{
				Limit: 5000,
			},
			wantErr: true,
		},
		{
			name: "empty Limit",
			budget: Budget{
				Category: "mashrooms",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.budget.Validate()

			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
