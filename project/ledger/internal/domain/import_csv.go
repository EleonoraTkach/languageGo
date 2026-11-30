package domain

type ImportError struct {
	Index   int    `json:"index"`
	Message string `json:"message"`
}

type ImportSummary struct {
	Accepted int           `json:"accepted"`
	Rejected int           `json:"rejected"`
	Errors   []ImportError `json:"errors"`
}
