package domain

type CategorySummaryF struct {
	Category string  `json:"category"`
	Amount   float64 `json:"amount"`
}

type ReportSummaryF struct {
	From       string             `json:"from"`
	To         string             `json:"to"`
	Total      float64            `json:"total"`
	ByCategory []CategorySummaryF `json:"by_category"`
}
