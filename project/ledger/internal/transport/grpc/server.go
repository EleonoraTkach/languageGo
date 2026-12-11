package grpc

import (
	"context"
	"errors"

	ledgerv1 "ledger/gen/ledger/v1"
	d "ledger/internal/domain"
	"ledger/internal/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Server struct {
	ledgerv1.UnimplementedLedgerServiceServer
	service service.Service
}

func NewServer(svc service.Service) *Server {
	return &Server{
		service: svc,
	}
}

func (s *Server) Ping(
	ctx context.Context,
	req *ledgerv1.PingRequest,
) (*ledgerv1.PingResponse, error) {
	return &ledgerv1.PingResponse{
		Status: "pong",
	}, nil
}

func (s *Server) AddTransaction(
	ctx context.Context,
	req *ledgerv1.AddTransactionRequest,
) (*ledgerv1.TransactionResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	if req.Date == nil || !req.Date.IsValid() {
		return nil, status.Error(codes.InvalidArgument, "invalid transaction date")
	}

	tx := d.Transaction{
		Amount:      req.Amount,
		Category:    req.Category,
		Description: req.Description,
		Date:        req.Date.AsTime(),
	}

	createdTx, err := s.service.AddTransaction(ctx, tx)

	if err != nil {
		return nil, mapError(err)
	}

	return &ledgerv1.TransactionResponse{
		Id:          int64(createdTx.ID),
		Amount:      createdTx.Amount,
		Category:    createdTx.Category,
		Description: createdTx.Description,
		Date:        timestamppb.New(createdTx.Date),
	}, nil
}

func (s *Server) ListTransactions(
	ctx context.Context,
	req *ledgerv1.ListTransactionsRequest,
) (*ledgerv1.ListTransactionsResponse, error) {
	transactions, err := s.service.ListTransactions(ctx)
	if err != nil {
		return nil, mapError(err)
	}

	response := &ledgerv1.ListTransactionsResponse{
		Transactions: make([]*ledgerv1.TransactionResponse, 0, len(transactions)),
	}

	for _, tx := range transactions {
		response.Transactions = append(response.Transactions, &ledgerv1.TransactionResponse{
			Id:          int64(tx.ID),
			Amount:      tx.Amount,
			Category:    tx.Category,
			Description: tx.Description,
			Date:        timestamppb.New(tx.Date),
		})
	}

	return response, nil
}

func (s *Server) SetBudget(
	ctx context.Context,
	req *ledgerv1.SetBudgetRequest,
) (*ledgerv1.BudgetResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	budget := d.Budget{
		Category: req.Category,
		Limit:    req.Limit,
	}

	if err := s.service.SetBudget(ctx, budget); err != nil {
		return nil, mapError(err)
	}

	return &ledgerv1.BudgetResponse{
		Category: budget.Category,
		Limit:    budget.Limit,
	}, nil
}

func (s *Server) ListBudgets(
	ctx context.Context,
	req *ledgerv1.ListBudgetsRequest,
) (*ledgerv1.ListBudgetsResponse, error) {
	budgets, err := s.service.ListBudgets(ctx)
	if err != nil {
		return nil, mapError(err)
	}

	response := &ledgerv1.ListBudgetsResponse{
		Budgets: make([]*ledgerv1.BudgetResponse, 0, len(budgets)),
	}

	for _, budget := range budgets {
		response.Budgets = append(response.Budgets, &ledgerv1.BudgetResponse{
			Category: budget.Category,
			Limit:    budget.Limit,
		})
	}

	return response, nil
}

func (s *Server) GetReportSummary(
	ctx context.Context,
	req *ledgerv1.GetReportSummaryRequest,
) (*ledgerv1.GetReportSummaryResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	if req.From == nil || !req.From.IsValid() {
		return nil, status.Error(codes.InvalidArgument, "invalid from date")
	}

	if req.To == nil || !req.To.IsValid() {
		return nil, status.Error(codes.InvalidArgument, "invalid to date")
	}

	from := req.From.AsTime()
	to := req.To.AsTime()

	if from.After(to) {
		return nil, status.Error(
			codes.InvalidArgument,
			"from date must not be after to date",
		)
	}

	summary, err := s.service.GetReportSummary(ctx, from, to)
	if err != nil {
		return nil, mapError(err)
	}

	response := &ledgerv1.GetReportSummaryResponse{
		Categories:    make([]*ledgerv1.CategoryReportBudget, 0, len(summary.Categories)),
		TotalExpenses: summary.TotalExpenses,
	}

	for _, category := range summary.Categories {
		response.Categories = append(
			response.Categories,
			&ledgerv1.CategoryReportBudget{
				Category:    category.Category,
				BudgetLimit: category.BudgetLimit,
				Spent:       category.Spent,
				BudgetUsage: category.BudgetUsage,
			},
		)
	}

	return response, nil
}

func (s *Server) ImportTransactions(
	ctx context.Context,
	req *ledgerv1.ImportTransactionsRequest,
) (*ledgerv1.ImportTransactionsResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"request is required",
		)
	}

	transactions := make([]d.Transaction, 0, len(req.Transactions))

	for _, item := range req.Transactions {
		var tx d.Transaction

		if item != nil {
			tx = d.Transaction{
				Amount:      item.Amount,
				Category:    item.Category,
				Description: item.Description,
			}

			if item.Date != nil && item.Date.IsValid() {
				tx.Date = item.Date.AsTime()
			}
		}

		transactions = append(transactions, tx)
	}

	summary, err := s.service.ImportTransactions(
		ctx,
		transactions,
		int(req.Workers),
	)

	if err != nil {
		return nil, mapError(err)
	}

	response := &ledgerv1.ImportTransactionsResponse{
		Accepted: int32(summary.Accepted),
		Rejected: int32(summary.Rejected),
		Errors:   make([]*ledgerv1.ImportError, 0, len(summary.Errors)),
	}

	for _, importErr := range summary.Errors {
		response.Errors = append(
			response.Errors,
			&ledgerv1.ImportError{
				Index:   int32(importErr.Index),
				Message: importErr.Message,
			},
		)
	}

	return response, nil
}

func (s *Server) ExportTransactions(
	ctx context.Context,
	req *ledgerv1.ExportTransactionsRequest,
) (*ledgerv1.ExportTransactionsResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"request is required",
		)
	}

	csvData, err := s.service.ExportTransactions(ctx)
	if err != nil {
		return nil, mapError(err)
	}

	return &ledgerv1.ExportTransactionsResponse{
		CsvData: csvData,
	}, nil
}

func mapError(err error) error {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "request timeout")

	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")

	case errors.Is(err, d.ErrBudgetExceeded):
		return status.Error(codes.ResourceExhausted, err.Error())

	case errors.Is(err, d.ErrBudgetNotFound):
		return status.Error(codes.NotFound, err.Error())

	case errors.Is(err, d.ErrInvalidArgument):
		return status.Error(codes.InvalidArgument, err.Error())

	default:
		return status.Error(codes.Internal, err.Error())
	}
}
