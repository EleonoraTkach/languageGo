package service

import (
	"context"
	"time"
)

type Ledger interface {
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
	GetReportSummary(
		ctx context.Context,
		from time.Time,
		to time.Time,
	) (ReportSummaryBudget, error)
}
