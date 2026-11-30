package api

type BulkImportRequest struct {
	Workers      int                        `json:"workers"`
	Transactions []CreateTransactionRequest `json:"transactions"`
}

type ImportErrorResponse struct {
	Index   int    `json:"index"`
	Message string `json:"message"`
}

type ImportSummaryResponse struct {
	Accepted int                   `json:"accepted"`
	Rejected int                   `json:"rejected"`
	Errors   []ImportErrorResponse `json:"errors"`
}
