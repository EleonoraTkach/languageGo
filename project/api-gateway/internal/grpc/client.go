package grpc

import (
	"context"
	"fmt"
	"time"

	ledgerv1 "api-gateway/gen/ledger/v1"
	"api-gateway/internal/identity"
	"api-gateway/internal/service"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Client struct {
	conn   *grpc.ClientConn
	client ledgerv1.LedgerServiceClient
}

type mappedError struct {
	kind    error
	message string
}

func (e *mappedError) Error() string {
	return e.message
}

func (e *mappedError) Unwrap() error {
	return e.kind
}

func NewClient(target string) (*Client, error) {
	conn, err := grpc.NewClient(
		target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create gRPC connection: %w", err)
	}

	return &Client{
		conn:   conn,
		client: ledgerv1.NewLedgerServiceClient(conn),
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func withUserMetadata(ctx context.Context) context.Context {
	userID, ok := identity.UserIDFromContext(ctx)
	if !ok {
		return ctx
	}

	return metadata.AppendToOutgoingContext(
		ctx,
		"x-user-id",
		fmt.Sprintf("%d", userID),
	)
}

func mapGRPCError(err error) error {
	if err == nil {
		return nil
	}

	grpcStatus, ok := status.FromError(err)
	if !ok {
		return fmt.Errorf("%w: %v", service.ErrInternal, err)
	}

	var serviceErr error

	switch grpcStatus.Code() {
	case codes.InvalidArgument:
		serviceErr = service.ErrInvalidArgument

	case codes.ResourceExhausted, codes.FailedPrecondition:
		serviceErr = service.ErrBudgetExceeded

	case codes.NotFound:
		serviceErr = service.ErrNotFound

	case codes.DeadlineExceeded:
		serviceErr = service.ErrTimeout

	case codes.Canceled:
		serviceErr = service.ErrCanceled

	default:
		serviceErr = service.ErrInternal
	}

	return &mappedError{
		kind:    serviceErr,
		message: grpcStatus.Message(),
	}
}

func (c *Client) Ping(ctx context.Context) error {
	_, err := c.client.Ping(
		withUserMetadata(ctx),
		&ledgerv1.PingRequest{},
	)
	return mapGRPCError(err)
}

func (c *Client) AddTransaction(
	ctx context.Context,
	tx service.Transaction,
) (service.Transaction, error) {
	response, err := c.client.AddTransaction(
		withUserMetadata(ctx),
		&ledgerv1.AddTransactionRequest{
			Amount:      tx.Amount,
			Category:    tx.Category,
			Description: tx.Description,
			Date:        timestamppb.New(tx.Date),
		},
	)
	if err != nil {
		return service.Transaction{}, mapGRPCError(err)
	}

	return service.Transaction{
		ID:          response.GetId(),
		Amount:      response.GetAmount(),
		Category:    response.GetCategory(),
		Description: response.GetDescription(),
		Date:        response.GetDate().AsTime(),
	}, nil
}

func (c *Client) ListTransactions(
	ctx context.Context,
) ([]service.Transaction, error) {
	response, err := c.client.ListTransactions(
		withUserMetadata(ctx),
		&ledgerv1.ListTransactionsRequest{},
	)
	if err != nil {
		return nil, mapGRPCError(err)
	}

	transactions := make([]service.Transaction, 0, len(response.GetTransactions()))

	for _, tx := range response.GetTransactions() {
		item := service.Transaction{
			ID:          tx.GetId(),
			Amount:      tx.GetAmount(),
			Category:    tx.GetCategory(),
			Description: tx.GetDescription(),
		}

		if tx.GetDate() != nil {
			item.Date = tx.GetDate().AsTime()
		}

		transactions = append(transactions, item)
	}

	return transactions, nil
}

func (c *Client) SetBudget(
	ctx context.Context,
	budget service.Budget,
) (service.Budget, error) {
	response, err := c.client.SetBudget(
		withUserMetadata(ctx),
		&ledgerv1.SetBudgetRequest{
			Category: budget.Category,
			Limit:    budget.Limit,
		},
	)
	if err != nil {
		return service.Budget{}, mapGRPCError(err)
	}

	return service.Budget{
		Category: response.GetCategory(),
		Limit:    response.GetLimit(),
	}, nil
}

func (c *Client) ListBudgets(
	ctx context.Context,
) ([]service.Budget, error) {
	response, err := c.client.ListBudgets(
		withUserMetadata(ctx),
		&ledgerv1.ListBudgetsRequest{},
	)
	if err != nil {
		return nil, mapGRPCError(err)
	}

	budgets := make([]service.Budget, 0, len(response.GetBudgets()))

	for _, budget := range response.GetBudgets() {
		budgets = append(budgets, service.Budget{
			Category: budget.GetCategory(),
			Limit:    budget.GetLimit(),
		})
	}

	return budgets, nil
}

func (c *Client) GetReportSummary(
	ctx context.Context,
	from time.Time,
	to time.Time,
) (service.ReportSummaryBudget, error) {
	response, err := c.client.GetReportSummary(
		withUserMetadata(ctx),
		&ledgerv1.GetReportSummaryRequest{
			From: timestamppb.New(from),
			To:   timestamppb.New(to),
		},
	)
	if err != nil {
		return service.ReportSummaryBudget{}, mapGRPCError(err)
	}

	summary := service.ReportSummaryBudget{
		Categories:    make([]service.CategoryReportBudget, 0, len(response.GetCategories())),
		TotalExpenses: response.GetTotalExpenses(),
	}

	for _, category := range response.GetCategories() {
		summary.Categories = append(summary.Categories, service.CategoryReportBudget{
			Category:    category.GetCategory(),
			BudgetLimit: category.GetBudgetLimit(),
			Spent:       category.GetSpent(),
			BudgetUsage: category.GetBudgetUsage(),
		})
	}

	return summary, nil
}

func (c *Client) ImportTransactions(
	ctx context.Context,
	transactions []service.Transaction,
	workers int,
) (service.ImportSummary, error) {
	request := &ledgerv1.ImportTransactionsRequest{
		Workers:      int32(workers),
		Transactions: make([]*ledgerv1.AddTransactionRequest, 0, len(transactions)),
	}

	for _, tx := range transactions {
		request.Transactions = append(
			request.Transactions,
			&ledgerv1.AddTransactionRequest{
				Amount:      tx.Amount,
				Category:    tx.Category,
				Description: tx.Description,
				Date:        timestamppb.New(tx.Date),
			},
		)
	}

	response, err := c.client.ImportTransactions(
		withUserMetadata(ctx),
		request,
	)
	if err != nil {
		return service.ImportSummary{}, mapGRPCError(err)
	}

	summary := service.ImportSummary{
		Accepted: int(response.GetAccepted()),
		Rejected: int(response.GetRejected()),
		Errors:   make([]service.ImportError, 0, len(response.GetErrors())),
	}

	for _, item := range response.GetErrors() {
		summary.Errors = append(summary.Errors, service.ImportError{
			Index:   int(item.GetIndex()),
			Message: item.GetMessage(),
		})
	}

	return summary, nil
}

func (c *Client) ExportTransactions(
	ctx context.Context,
) ([]byte, error) {
	response, err := c.client.ExportTransactions(
		withUserMetadata(ctx),
		&ledgerv1.ExportTransactionsRequest{},
	)
	if err != nil {
		return nil, mapGRPCError(err)
	}

	return response.GetCsvData(), nil
}

var _ service.Ledger = (*Client)(nil)
