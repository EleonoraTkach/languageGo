package api

type CategoryReportResponse struct {
	Category    string  `json:"category"`
	BudgetLimit float64 `json:"budget_limit"`
	Spent       float64 `json:"spent"`
	BudgetUsage float64 `json:"budget_usage"`
}

type ReportSummaryResponse struct {
	Categories    []CategoryReportResponse `json:"categories"`
	TotalExpenses float64                  `json:"total_expenses"`
}
