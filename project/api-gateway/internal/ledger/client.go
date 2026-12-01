package ledger

import (
	"context"
	"time"
)

type Transaction struct {
	ID          int64
	Amount      float64
	Category    string
	Description string
	Date        time.Time
}

type Budget struct {
	Category string
	Limit    float64
}

type CategoryReportBudget struct {
	Category    string
	BudgetLimit float64
	Spent       float64
	BudgetUsage float64
}

type ReportSummaryBudget struct {
	Categories    []CategoryReportBudget
	TotalExpenses float64
}

type ImportError struct {
	Index   int
	Message string
}

type ImportSummary struct {
	Accepted int
	Rejected int
	Errors   []ImportError
}

type Client interface {
	Ping(ctx context.Context) error
	AddTransaction(ctx context.Context, tx Transaction) (Transaction, error)
	ListTransactions(ctx context.Context) ([]Transaction, error)
	SetBudget(ctx context.Context, budget Budget) (Budget, error)
	ListBudgets(ctx context.Context) ([]Budget, error)
	ImportTransactions(
		ctx context.Context,
		transactions []Transaction,
		workers int,
	) (ImportSummary, error)
	ExportTransactions(ctx context.Context) ([]byte, error)

	GetReportSummary(ctx context.Context, from time.Time, to time.Time) (ReportSummaryBudget, error)
}
