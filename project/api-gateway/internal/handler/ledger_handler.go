package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	api "api-gateway/internal/api"
	"api-gateway/internal/service"
)

type Server struct {
	ledger service.Ledger
}

func NewServer(client service.Ledger) *Server {
	return &Server{
		ledger: client,
	}
}

func (s *Server) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var req api.CreateTransactionRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid JSON",
		})
		return
	}

	date, err := time.Parse(time.RFC3339, req.Date)
	if err != nil {
		date = time.Time{}
	}

	tx := service.Transaction{
		Amount:      req.Amount,
		Category:    req.Category,
		Description: req.Description,
		Date:        date,
	}

	createdTx, err := s.ledger.AddTransaction(r.Context(), tx)
	if err != nil {
		log.Printf("add transaction: %v", err)
		writeLedgerError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, api.TransactionResponse{
		ID:          strconv.FormatInt(createdTx.ID, 10),
		Amount:      createdTx.Amount,
		Category:    createdTx.Category,
		Description: createdTx.Description,
		Date:        createdTx.Date,
	})
}

func (s *Server) ListTransactions(w http.ResponseWriter, r *http.Request) {
	transactions, err := s.ledger.ListTransactions(r.Context())
	if err != nil {
		log.Printf("list transactions: %v", err)
		writeLedgerError(w, err)
		return
	}

	response := make([]api.TransactionResponse, 0, len(transactions))

	for _, tx := range transactions {
		response = append(response, api.TransactionResponse{
			ID:          strconv.FormatInt(tx.ID, 10),
			Amount:      tx.Amount,
			Category:    tx.Category,
			Description: tx.Description,
			Date:        tx.Date,
		})
	}

	WriteJSON(w, http.StatusOK, response)
}

func (s *Server) CreateBudget(w http.ResponseWriter, r *http.Request) {
	var req api.CreateBudgetRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid JSON",
		})
		return
	}

	budget := service.Budget{
		Category: req.Category,
		Limit:    req.Limit,
	}

	createdBudget, err := s.ledger.SetBudget(r.Context(), budget)
	if err != nil {
		log.Printf("set budget: %v", err)
		writeLedgerError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, api.BudgetResponse{
		Category: createdBudget.Category,
		Limit:    createdBudget.Limit,
	})
}

func (s *Server) ListBudgets(w http.ResponseWriter, r *http.Request) {
	budgets, err := s.ledger.ListBudgets(r.Context())
	if err != nil {
		log.Printf("list budget: %v", err)
		writeLedgerError(w, err)
		return
	}

	response := make([]api.BudgetResponse, 0, len(budgets))

	for _, budget := range budgets {
		response = append(response, api.BudgetResponse{
			Category: budget.Category,
			Limit:    budget.Limit,
		})
	}

	WriteJSON(w, http.StatusOK, response)
}

func writeLedgerError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidArgument):
		WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})

	case errors.Is(err, service.ErrBudgetExceeded):
		WriteJSON(w, http.StatusConflict, map[string]string{
			"error": err.Error(),
		})

	case errors.Is(err, service.ErrNotFound):
		WriteJSON(w, http.StatusNotFound, map[string]string{
			"error": err.Error(),
		})

	case errors.Is(err, service.ErrTimeout):
		WriteJSON(w, http.StatusGatewayTimeout, map[string]string{
			"error": err.Error(),
		})

	case errors.Is(err, service.ErrCanceled):
		WriteJSON(w, http.StatusGatewayTimeout, map[string]string{
			"error": err.Error(),
		})

	default:
		WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}
}

func (s *Server) ReportSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}

	fromValue := r.URL.Query().Get("from")
	if fromValue == "" {
		WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "query parameter 'from' is required",
		})
		return
	}

	toValue := r.URL.Query().Get("to")
	if toValue == "" {
		WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "query parameter 'to' is required",
		})
		return
	}

	const dateLayout = "2006-01-02"

	from, err := time.Parse(dateLayout, fromValue)
	if err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid 'from' date: expected YYYY-MM-DD",
		})
		return
	}

	to, err := time.Parse(dateLayout, toValue)
	if err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid 'to' date: expected YYYY-MM-DD",
		})
		return
	}

	if from.After(to) {
		WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "'from' date must not be after 'to' date",
		})
		return
	}

	summary, err := s.ledger.GetReportSummary(r.Context(), from, to)
	if err != nil {
		log.Printf("failed to get report summary: %v", err)
		writeLedgerError(w, err)
		return
	}

	response := api.ReportSummaryResponse{
		Categories:    make([]api.CategoryReportResponse, 0, len(summary.Categories)),
		TotalExpenses: summary.TotalExpenses,
	}

	for _, category := range summary.Categories {
		response.Categories = append(response.Categories, api.CategoryReportResponse{
			Category:    category.Category,
			BudgetLimit: category.BudgetLimit,
			Spent:       category.Spent,
			BudgetUsage: category.BudgetUsage,
		})
	}

	WriteJSON(w, http.StatusOK, response)
}

func (s *Server) BulkImportTransactions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}

	var req api.BulkImportRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid JSON",
		})
		return
	}

	if len(req.Transactions) == 0 {
		WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "transactions must not be empty",
		})
		return
	}

	transactions := make([]service.Transaction, 0, len(req.Transactions))

	for _, item := range req.Transactions {
		date, err := time.Parse(time.RFC3339, item.Date)
		if err != nil {
			date = time.Time{}
		}

		transactions = append(transactions, service.Transaction{
			Amount:      item.Amount,
			Category:    item.Category,
			Description: item.Description,
			Date:        date,
		})
	}

	summary, err := s.ledger.ImportTransactions(
		r.Context(),
		transactions,
		req.Workers,
	)
	if err != nil {
		log.Printf("bulk import transactions: %v", err)
		writeLedgerError(w, err)
		return
	}

	response := api.ImportSummaryResponse{
		Accepted: summary.Accepted,
		Rejected: summary.Rejected,
		Errors:   make([]api.ImportErrorResponse, 0, len(summary.Errors)),
	}

	for _, item := range summary.Errors {
		response.Errors = append(response.Errors, api.ImportErrorResponse{
			Index:   item.Index,
			Message: item.Message,
		})
	}

	WriteJSON(w, http.StatusOK, response)
}

func (s *Server) ExportTransactions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}

	csvData, err := s.ledger.ExportTransactions(r.Context())
	if err != nil {
		log.Printf("export transactions: %v", err)
		writeLedgerError(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set(
		"Content-Disposition",
		`attachment; filename="transactions.csv"`,
	)

	w.WriteHeader(http.StatusOK)

	if _, err := w.Write(csvData); err != nil {
		log.Printf("write CSV response: %v", err)
	}
}
