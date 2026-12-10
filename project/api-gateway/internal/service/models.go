package service

import "time"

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
