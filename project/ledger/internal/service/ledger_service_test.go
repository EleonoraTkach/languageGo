package service

import (
	"context"
	"encoding/csv"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	d "ledger/internal/domain"
	"ledger/internal/identity"

	"encoding/json"

	"github.com/stretchr/testify/require"
)

// ====================
// Test errors
// ====================

var errTestRepository = errors.New("repository error")

// ====================
// Budget repository mock
// ====================

type mockBudgetRepository struct {
	mu sync.Mutex

	setBudgetFunc   func(context.Context, d.Budget) error
	getBudgetFunc   func(context.Context, string) (d.Budget, error)
	listBudgetsFunc func(context.Context) ([]d.Budget, error)

	setCalls  int
	getCalls  int
	listCalls int
}

func (m *mockBudgetRepository) SetBudget(
	ctx context.Context,
	budget d.Budget,
) error {
	m.mu.Lock()
	m.setCalls++
	m.mu.Unlock()

	if m.setBudgetFunc != nil {
		return m.setBudgetFunc(ctx, budget)
	}

	return nil
}

func (m *mockBudgetRepository) GetBudgetByCategory(
	ctx context.Context,
	category string,
) (d.Budget, error) {
	m.mu.Lock()
	m.getCalls++
	m.mu.Unlock()

	if m.getBudgetFunc != nil {
		return m.getBudgetFunc(ctx, category)
	}

	return d.Budget{}, d.ErrBudgetNotFound
}

func (m *mockBudgetRepository) ListBudgets(
	ctx context.Context,
) ([]d.Budget, error) {
	m.mu.Lock()
	m.listCalls++
	m.mu.Unlock()

	if m.listBudgetsFunc != nil {
		return m.listBudgetsFunc(ctx)
	}

	return nil, nil
}

func (m *mockBudgetRepository) getCallCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.getCalls
}

func (m *mockBudgetRepository) setCallCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.setCalls
}

func (m *mockBudgetRepository) listCallCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.listCalls
}

// ====================
// Transaction repository mock
// ====================

type mockTransactionRepository struct {
	mu sync.Mutex

	addTransactionFunc   func(context.Context, d.Transaction) (d.Transaction, error)
	listTransactionsFunc func(context.Context) ([]d.Transaction, error)
	getSpentFunc         func(context.Context, string) (float64, error)
	getCategoriesFunc    func(context.Context) ([]string, error)
	getSpentPeriodFunc   func(context.Context, string, time.Time, time.Time) (float64, error)

	addCalls      int
	listCalls     int
	spentCalls    int
	categoryCalls int
	periodCalls   int
}

func (m *mockTransactionRepository) AddTransaction(
	ctx context.Context,
	tx d.Transaction,
) (d.Transaction, error) {
	m.mu.Lock()
	m.addCalls++
	m.mu.Unlock()

	if m.addTransactionFunc != nil {
		return m.addTransactionFunc(ctx, tx)
	}

	return tx, nil
}

func (m *mockTransactionRepository) ListTransactions(
	ctx context.Context,
) ([]d.Transaction, error) {
	m.mu.Lock()
	m.listCalls++
	m.mu.Unlock()

	if m.listTransactionsFunc != nil {
		return m.listTransactionsFunc(ctx)
	}

	return nil, nil
}

func (m *mockTransactionRepository) GetSpentByCategory(
	ctx context.Context,
	category string,
) (float64, error) {
	m.mu.Lock()
	m.spentCalls++
	m.mu.Unlock()

	if m.getSpentFunc != nil {
		return m.getSpentFunc(ctx, category)
	}

	return 0, nil
}

func (m *mockTransactionRepository) GetCategories(
	ctx context.Context,
) ([]string, error) {
	m.mu.Lock()
	m.categoryCalls++
	m.mu.Unlock()

	if m.getCategoriesFunc != nil {
		return m.getCategoriesFunc(ctx)
	}

	return nil, nil
}

func (m *mockTransactionRepository) GetSpentByCategoryAndPeriod(
	ctx context.Context,
	category string,
	from time.Time,
	to time.Time,
) (float64, error) {
	m.mu.Lock()
	m.periodCalls++
	m.mu.Unlock()

	if m.getSpentPeriodFunc != nil {
		return m.getSpentPeriodFunc(ctx, category, from, to)
	}

	return 0, nil
}

func (m *mockTransactionRepository) addCallCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.addCalls
}

func (m *mockTransactionRepository) listCallCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.listCalls
}

func (m *mockTransactionRepository) spentCallCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.spentCalls
}

func (m *mockTransactionRepository) categoryCallCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.categoryCalls
}

func (m *mockTransactionRepository) periodCallCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.periodCalls
}

// ====================
// Redis repository mock
// ====================

type mockCache struct {
	mu sync.Mutex

	data map[string][]byte

	getErr    error
	setErr    error
	deleteErr error

	getCalls    int
	setCalls    int
	deleteCalls int
}

func newMockCache() *mockCache {
	return &mockCache{
		data: make(map[string][]byte),
	}
}

func (m *mockCache) Get(
	ctx context.Context,
	key string,
) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.getCalls++

	if m.getErr != nil {
		return nil, m.getErr
	}

	value, ok := m.data[key]
	if !ok {
		return nil, ErrCacheMiss
	}

	return append([]byte(nil), value...), nil
}

func (m *mockCache) Set(
	ctx context.Context,
	key string,
	value []byte,
	ttl time.Duration,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.setCalls++

	if m.setErr != nil {
		return m.setErr
	}

	m.data[key] = append([]byte(nil), value...)
	return nil
}

func (m *mockCache) Delete(
	ctx context.Context,
	key string,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.deleteCalls++

	if m.deleteErr != nil {
		return m.deleteErr
	}

	delete(m.data, key)
	return nil
}

func (m *mockCache) DeleteByPrefix(
	ctx context.Context,
	prefix string,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.deleteCalls++

	if m.deleteErr != nil {
		return m.deleteErr
	}

	for key := range m.data {
		if strings.HasPrefix(key, prefix) {
			delete(m.data, key)
		}
	}

	return nil
}

// ====================
// Helpers
// ====================

func newTestService(
	budgets *mockBudgetRepository,
	transactions *mockTransactionRepository,
	cache Cache,
) *LedgerService {
	return NewLedgerService(budgets, transactions, cache)
}

func testContext() context.Context {
	return identity.WithUserID(context.Background(), 1)
}

func validTransaction() d.Transaction {
	return d.Transaction{
		ID:          1,
		Amount:      100,
		Category:    "Food",
		Description: "Lunch",
		Date:        time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC),
	}
}

// ====================
// AddTransaction tests
// ====================

func TestAddTransaction(t *testing.T) {
	tests := []struct {
		name          string
		tx            d.Transaction
		budgetFunc    func(context.Context, string) (d.Budget, error)
		spentFunc     func(context.Context, string) (float64, error)
		addFunc       func(context.Context, d.Transaction) (d.Transaction, error)
		expectedError error
		expectedCalls int
	}{
		{
			name: "successful transaction",
			tx:   validTransaction(),
			budgetFunc: func(context.Context, string) (d.Budget, error) {
				return d.Budget{Category: "Food", Limit: 500}, nil
			},
			spentFunc: func(context.Context, string) (float64, error) {
				return 100, nil
			},
			expectedCalls: 1,
		},
		{
			name: "transaction without budget",
			tx:   validTransaction(),
			budgetFunc: func(context.Context, string) (d.Budget, error) {
				return d.Budget{}, d.ErrBudgetNotFound
			},
			expectedCalls: 1,
		},
		{
			name: "budget exceeded",
			tx:   validTransaction(),
			budgetFunc: func(context.Context, string) (d.Budget, error) {
				return d.Budget{Limit: 150}, nil
			},
			spentFunc: func(context.Context, string) (float64, error) {
				return 100, nil
			},
			expectedError: d.ErrBudgetExceeded,
		},
		{
			name:          "invalid transaction",
			tx:            d.Transaction{},
			expectedError: errors.New("amount must be greater than 0"),
		},
		{
			name: "budget repository error",
			tx:   validTransaction(),
			budgetFunc: func(context.Context, string) (d.Budget, error) {
				return d.Budget{}, errTestRepository
			},
			expectedError: errTestRepository,
		},
		{
			name: "spent calculation error",
			tx:   validTransaction(),
			budgetFunc: func(context.Context, string) (d.Budget, error) {
				return d.Budget{Limit: 500}, nil
			},
			spentFunc: func(context.Context, string) (float64, error) {
				return 0, errTestRepository
			},
			expectedError: errTestRepository,
		},
		{
			name: "add transaction repository error",
			tx:   validTransaction(),
			budgetFunc: func(context.Context, string) (d.Budget, error) {
				return d.Budget{Limit: 500}, nil
			},
			addFunc: func(context.Context, d.Transaction) (d.Transaction, error) {
				return d.Transaction{}, errTestRepository
			},
			expectedError: errTestRepository,
			expectedCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			budgets := &mockBudgetRepository{
				getBudgetFunc: tt.budgetFunc,
			}

			transactions := &mockTransactionRepository{
				getSpentFunc:       tt.spentFunc,
				addTransactionFunc: tt.addFunc,
			}

			svc := newTestService(budgets, transactions, nil)

			_, err := svc.AddTransaction(context.Background(), tt.tx)

			if tt.expectedError != nil {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if !strings.Contains(err.Error(), tt.expectedError.Error()) {
					t.Fatalf(
						"expected error containing %q, got %q",
						tt.expectedError,
						err,
					)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got := transactions.addCallCount(); got != tt.expectedCalls {
				t.Errorf("expected %d add calls, got %d", tt.expectedCalls, got)
			}
		})
	}
}

func TestAddTransactionCanceledContext(t *testing.T) {
	budgets := &mockBudgetRepository{}
	transactions := &mockTransactionRepository{}

	svc := newTestService(budgets, transactions, nil)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := svc.AddTransaction(ctx, validTransaction())

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if budgets.getCallCount() != 0 {
		t.Error("budget repository should not be called")
	}

	if transactions.addCallCount() != 0 {
		t.Error("transaction repository should not be called")
	}
}

// ====================
// SetBudget tests
// ====================

func TestSetBudget(t *testing.T) {
	tests := []struct {
		name          string
		budget        d.Budget
		spent         float64
		spentErr      error
		setErr        error
		expectedError string
	}{
		{
			name: "successful budget creation",
			budget: d.Budget{
				Category: "Food",
				Limit:    1000,
			},
			spent: 500,
		},
		{
			name:          "invalid budget",
			budget:        d.Budget{},
			expectedError: "limit must be greater than 0",
		},
		{
			name: "spent amount exceeds budget",
			budget: d.Budget{
				Category: "Food",
				Limit:    100,
			},
			spent:         200,
			expectedError: "less than already spent amount",
		},
		{
			name: "spent repository error",
			budget: d.Budget{
				Category: "Food",
				Limit:    1000,
			},
			spentErr:      errTestRepository,
			expectedError: "failed to get spent amount",
		},
		{
			name: "set budget repository error",
			budget: d.Budget{
				Category: "Food",
				Limit:    1000,
			},
			setErr:        errTestRepository,
			expectedError: "failed to upsert budget",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			budgets := &mockBudgetRepository{
				setBudgetFunc: func(context.Context, d.Budget) error {
					return tt.setErr
				},
			}

			transactions := &mockTransactionRepository{
				getSpentFunc: func(context.Context, string) (float64, error) {
					return tt.spent, tt.spentErr
				},
			}

			svc := newTestService(budgets, transactions, nil)

			err := svc.SetBudget(context.Background(), tt.budget)

			if tt.expectedError == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tt.expectedError) {
				t.Fatalf("expected error containing %q, got %v", tt.expectedError, err)
			}
		})
	}
}

// ====================
// GetBudget tests
// ====================

func TestGetBudget(t *testing.T) {
	expected := d.Budget{
		Category: "Food",
		Limit:    1000,
	}

	budgets := &mockBudgetRepository{
		getBudgetFunc: func(context.Context, string) (d.Budget, error) {
			return expected, nil
		},
	}

	svc := newTestService(budgets, &mockTransactionRepository{}, nil)

	result, err := svc.GetBudget(context.Background(), "Food")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != expected {
		t.Errorf("expected %+v, got %+v", expected, result)
	}
}

// ====================
// ListTransactions tests
// ====================

func TestListTransactions(t *testing.T) {
	expected := []d.Transaction{validTransaction()}

	transactions := &mockTransactionRepository{
		listTransactionsFunc: func(context.Context) ([]d.Transaction, error) {
			return expected, nil
		},
	}

	svc := newTestService(&mockBudgetRepository{}, transactions, nil)

	result, err := svc.ListTransactions(context.Background())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("expected 1 transaction, got %d", len(result))
	}

	if result[0].ID != expected[0].ID {
		t.Errorf("unexpected transaction ID: %d", result[0].ID)
	}
}

// ====================
// calculateBudgetUsage tests
// ====================

func TestCalculateBudgetUsage(t *testing.T) {
	tests := []struct {
		name     string
		spent    float64
		budget   float64
		expected float64
	}{
		{"normal usage", 50, 100, 50},
		{"full usage", 100, 100, 100},
		{"over budget", 150, 100, 150},
		{"zero budget", 50, 0, 0},
		{"negative budget", 50, -100, 0},
		{"zero spent", 0, 100, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calculateBudgetUsage(tt.spent, tt.budget)

			if result != tt.expected {
				t.Errorf("expected %.2f, got %.2f", tt.expected, result)
			}
		})
	}
}

// ====================
// GetReportSummary tests
// ====================

func TestGetReportSummary(t *testing.T) {
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)

	tests := []struct {
		name          string
		categories    []string
		spent         map[string]float64
		budgetLimits  map[string]float64
		expectedTotal float64
		expectedCount int
	}{
		{
			name:       "successful report",
			categories: []string{"Food", "Transport"},
			spent: map[string]float64{
				"Food":      300,
				"Transport": 100,
			},
			budgetLimits: map[string]float64{
				"Food":      600,
				"Transport": 200,
			},
			expectedTotal: 400,
			expectedCount: 2,
		},
		{
			name:       "category without budget",
			categories: []string{"Food"},
			spent: map[string]float64{
				"Food": 300,
			},
			expectedTotal: 300,
			expectedCount: 1,
		},
		{
			name:          "empty categories",
			categories:    []string{},
			expectedCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			budgets := &mockBudgetRepository{
				getBudgetFunc: func(_ context.Context, category string) (d.Budget, error) {
					limit, ok := tt.budgetLimits[category]

					if !ok {
						return d.Budget{}, d.ErrBudgetNotFound
					}

					return d.Budget{
						Category: category,
						Limit:    limit,
					}, nil
				},
			}

			transactions := &mockTransactionRepository{
				getCategoriesFunc: func(context.Context) ([]string, error) {
					return tt.categories, nil
				},
				getSpentPeriodFunc: func(
					_ context.Context,
					category string,
					_ time.Time,
					_ time.Time,
				) (float64, error) {
					return tt.spent[category], nil
				},
			}

			svc := newTestService(budgets, transactions, nil)

			summary, err := svc.GetReportSummary(testContext(), from, to)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(summary.Categories) != tt.expectedCount {
				t.Errorf(
					"expected %d categories, got %d",
					tt.expectedCount,
					len(summary.Categories),
				)
			}

			if summary.TotalExpenses != tt.expectedTotal {
				t.Errorf(
					"expected total %.2f, got %.2f",
					tt.expectedTotal,
					summary.TotalExpenses,
				)
			}

			if tt.name == "successful report" {
				for _, category := range summary.Categories {
					switch category.Category {
					case "Food", "Transport":
						if category.BudgetUsage != 50 {
							t.Errorf(
								"expected %s usage 50%%, got %.2f",
								category.Category,
								category.BudgetUsage,
							)
						}
					}
				}
			}
		})
	}
}

func TestGetReportSummaryMissingUserID(t *testing.T) {
	svc := newTestService(
		&mockBudgetRepository{},
		&mockTransactionRepository{},
		nil,
	)

	_, err := svc.GetReportSummary(context.Background(), time.Now(), time.Now())

	if err == nil {
		t.Fatal("expected missing user ID error")
	}
}

func TestGetReportSummaryCanceledContext(t *testing.T) {
	svc := newTestService(
		&mockBudgetRepository{},
		&mockTransactionRepository{},
		nil,
	)

	ctx, cancel := context.WithCancel(testContext())
	cancel()

	_, err := svc.GetReportSummary(ctx, time.Now(), time.Now())

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestGetReportSummaryRepositoryError(t *testing.T) {
	transactions := &mockTransactionRepository{
		getCategoriesFunc: func(context.Context) ([]string, error) {
			return nil, errTestRepository
		},
	}

	svc := newTestService(&mockBudgetRepository{}, transactions, nil)

	_, err := svc.GetReportSummary(testContext(), time.Now(), time.Now())

	if !errors.Is(err, errTestRepository) {
		t.Fatalf("expected repository error, got %v", err)
	}
}

// ====================
// ImportTransactions tests
// ====================

func TestImportTransactions(t *testing.T) {
	input := []d.Transaction{
		validTransaction(),
		{
			ID:          2,
			Amount:      200,
			Category:    "Transport",
			Description: "Taxi",
			Date:        time.Now(),
		},
		{
			ID:       3,
			Amount:   -100,
			Category: "Food",
			Date:     time.Now(),
		},
	}

	budgets := &mockBudgetRepository{}

	repo := &mockTransactionRepository{
		addTransactionFunc: func(_ context.Context, tx d.Transaction) (d.Transaction, error) {
			return tx, nil
		},
	}

	svc := newTestService(budgets, repo, nil)

	summary, err := svc.ImportTransactions(context.Background(), input, 2)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if summary.Accepted != 2 {
		t.Errorf("expected 2 accepted, got %d", summary.Accepted)
	}

	if summary.Rejected != 1 {
		t.Errorf("expected 1 rejected, got %d", summary.Rejected)
	}

	if len(summary.Errors) != 1 {
		t.Fatalf("expected 1 error, got %d", len(summary.Errors))
	}

	if summary.Errors[0].Index != 2 {
		t.Errorf("expected error index 2, got %d", summary.Errors[0].Index)
	}
}

func TestImportTransactionsEmpty(t *testing.T) {
	svc := newTestService(
		&mockBudgetRepository{},
		&mockTransactionRepository{},
		nil,
	)

	summary, err := svc.ImportTransactions(context.Background(), nil, 5)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if summary.Accepted != 0 || summary.Rejected != 0 {
		t.Error("expected empty summary")
	}
}

func TestImportTransactionsCanceledContext(t *testing.T) {
	svc := newTestService(
		&mockBudgetRepository{},
		&mockTransactionRepository{},
		nil,
	)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	summary, err := svc.ImportTransactions(
		ctx,
		[]d.Transaction{validTransaction()},
		2,
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if summary.Accepted != 0 {
		t.Errorf("expected 0 accepted, got %d", summary.Accepted)
	}
}

func TestImportTransactionsWorkers(t *testing.T) {
	tests := []struct {
		name    string
		workers int
	}{
		{"zero workers", 0},
		{"negative workers", -1},
		{"one worker", 1},
		{"more workers than transactions", 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockTransactionRepository{
				addTransactionFunc: func(
					_ context.Context,
					tx d.Transaction,
				) (d.Transaction, error) {
					return tx, nil
				},
			}

			svc := newTestService(
				&mockBudgetRepository{},
				repo,
				nil,
			)

			input := []d.Transaction{
				validTransaction(),
				validTransaction(),
				validTransaction(),
			}

			summary, err := svc.ImportTransactions(
				context.Background(),
				input,
				tt.workers,
			)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if summary.Accepted != 3 {
				t.Errorf("expected 3 accepted, got %d", summary.Accepted)
			}

			if got := repo.addCallCount(); got != 3 {
				t.Errorf("expected 3 repository calls, got %d", got)
			}
		})
	}
}

// ====================
// ExportTransactions tests
// ====================

func TestExportTransactions(t *testing.T) {
	expected := []d.Transaction{
		{
			ID:          1,
			Amount:      100.50,
			Category:    "Food",
			Description: "Lunch",
			Date:        time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC),
		},
		{
			ID:          2,
			Amount:      200,
			Category:    "Transport",
			Description: "Taxi",
			Date:        time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC),
		},
	}

	repo := &mockTransactionRepository{
		listTransactionsFunc: func(context.Context) ([]d.Transaction, error) {
			return expected, nil
		},
	}

	svc := newTestService(&mockBudgetRepository{}, repo, nil)

	data, err := svc.ExportTransactions(context.Background())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	reader := csv.NewReader(strings.NewReader(string(data)))

	records, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("failed to read CSV: %v", err)
	}

	if len(records) != 3 {
		t.Fatalf("expected 3 CSV records, got %d", len(records))
	}

	expectedHeader := []string{
		"id",
		"amount",
		"category",
		"description",
		"date",
	}

	for i, value := range expectedHeader {
		if records[0][i] != value {
			t.Errorf(
				"header column %d: expected %q, got %q",
				i,
				value,
				records[0][i],
			)
		}
	}

	if records[1][0] != "1" {
		t.Errorf("unexpected transaction ID: %s", records[1][0])
	}

	if records[1][1] != "100.50" {
		t.Errorf("unexpected amount: %s", records[1][1])
	}

	if records[1][2] != "Food" {
		t.Errorf("unexpected category: %s", records[1][2])
	}

	if records[1][3] != "Lunch" {
		t.Errorf("unexpected description: %s", records[1][3])
	}
}

func TestExportTransactionsRepositoryError(t *testing.T) {
	repo := &mockTransactionRepository{
		listTransactionsFunc: func(context.Context) ([]d.Transaction, error) {
			return nil, errTestRepository
		},
	}

	svc := newTestService(&mockBudgetRepository{}, repo, nil)

	_, err := svc.ExportTransactions(context.Background())

	if !errors.Is(err, errTestRepository) {
		t.Fatalf("expected repository error, got %v", err)
	}
}

func TestExportTransactionsCanceledContext(t *testing.T) {
	svc := newTestService(
		&mockBudgetRepository{},
		&mockTransactionRepository{},
		nil,
	)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := svc.ExportTransactions(ctx)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestListBudgetsCacheHit(t *testing.T) {
	expected := []d.Budget{
		{Category: "Food", Limit: 1000},
		{Category: "Transport", Limit: 500},
	}

	cache := newMockCache()

	// Предварительно помещаем данные в кэш.
	data, err := json.Marshal(expected)
	require.NoError(t, err)

	key := "budgets:all:1"
	cache.data[key] = data

	budgets := &mockBudgetRepository{}
	svc := newTestService(budgets, &mockTransactionRepository{}, cache)

	result, err := svc.ListBudgets(testContext())

	require.NoError(t, err)
	require.Equal(t, expected, result)

	require.Equal(t, 1, cache.getCalls)
	require.Equal(t, 0, cache.setCalls)
	require.Equal(t, 0, budgets.listCallCount())
}

func TestListBudgetsCacheMiss(t *testing.T) {
	expected := []d.Budget{
		{Category: "Food", Limit: 1000},
	}

	cache := newMockCache()

	budgets := &mockBudgetRepository{
		listBudgetsFunc: func(context.Context) ([]d.Budget, error) {
			return expected, nil
		},
	}

	svc := newTestService(budgets, &mockTransactionRepository{}, cache)

	result, err := svc.ListBudgets(testContext())

	require.NoError(t, err)
	require.Equal(t, expected, result)

	require.Equal(t, 1, cache.getCalls)
	require.Equal(t, 1, cache.setCalls)
	require.Equal(t, 1, budgets.listCallCount())

	// Проверяем, что результат действительно записан в кэш.
	cached, err := cache.Get(context.Background(), "budgets:all:1")
	require.NoError(t, err)

	var decoded []d.Budget
	require.NoError(t, json.Unmarshal(cached, &decoded))
	require.Equal(t, expected, decoded)
}

func TestListBudgetsCacheReadError(t *testing.T) {
	expected := []d.Budget{
		{Category: "Food", Limit: 1000},
	}

	cache := newMockCache()
	cache.getErr = errTestRepository

	budgets := &mockBudgetRepository{
		listBudgetsFunc: func(context.Context) ([]d.Budget, error) {
			return expected, nil
		},
	}

	svc := newTestService(budgets, &mockTransactionRepository{}, cache)

	result, err := svc.ListBudgets(testContext())

	require.NoError(t, err)
	require.Equal(t, expected, result)
	require.Equal(t, 1, budgets.listCallCount())
	require.Equal(t, 1, cache.setCalls)
}

func TestListBudgetsCacheWriteError(t *testing.T) {
	expected := []d.Budget{
		{Category: "Food", Limit: 1000},
	}

	cache := newMockCache()
	cache.setErr = errTestRepository

	budgets := &mockBudgetRepository{
		listBudgetsFunc: func(context.Context) ([]d.Budget, error) {
			return expected, nil
		},
	}

	svc := newTestService(budgets, &mockTransactionRepository{}, cache)

	result, err := svc.ListBudgets(testContext())

	require.NoError(t, err)
	require.Equal(t, expected, result)
	require.Equal(t, 1, budgets.listCallCount())
	require.Equal(t, 1, cache.setCalls)
}

func TestListBudgetsWithoutCache(t *testing.T) {
	expected := []d.Budget{
		{Category: "Food", Limit: 1000},
	}

	budgets := &mockBudgetRepository{
		listBudgetsFunc: func(context.Context) ([]d.Budget, error) {
			return expected, nil
		},
	}

	svc := newTestService(budgets, &mockTransactionRepository{}, nil)

	result, err := svc.ListBudgets(testContext())

	require.NoError(t, err)
	require.Equal(t, expected, result)
	require.Equal(t, 1, budgets.listCallCount())
}

func TestGetReportSummaryCacheHit(t *testing.T) {
	cache := newMockCache()

	budgets := &mockBudgetRepository{
		getBudgetFunc: func(context.Context, string) (d.Budget, error) {
			return d.Budget{Category: "Food", Limit: 1000}, nil
		},
	}

	transactions := &mockTransactionRepository{
		getCategoriesFunc: func(context.Context) ([]string, error) {
			return []string{"Food"}, nil
		},
		getSpentPeriodFunc: func(
			context.Context,
			string,
			time.Time,
			time.Time,
		) (float64, error) {
			return 300, nil
		},
	}

	svc := newTestService(budgets, transactions, cache)

	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)

	// Первый запрос: MISS, данные берутся из репозитория.
	first, err := svc.GetReportSummary(testContext(), from, to)
	require.NoError(t, err)

	require.Equal(t, 1, cache.setCalls)
	require.Equal(t, 1, transactions.categoryCallCount())

	// Второй запрос: HIT, репозитории повторно не вызываются.
	second, err := svc.GetReportSummary(testContext(), from, to)
	require.NoError(t, err)

	require.Equal(t, first, second)
	require.Equal(t, 2, cache.getCalls)
	require.Equal(t, 1, cache.setCalls)
	require.Equal(t, 1, transactions.categoryCallCount())
	require.Equal(t, 1, transactions.periodCallCount())
}

func TestGetReportSummaryCacheReadError(t *testing.T) {
	cache := newMockCache()
	cache.getErr = errTestRepository

	transactions := &mockTransactionRepository{
		getCategoriesFunc: func(context.Context) ([]string, error) {
			return []string{"Food"}, nil
		},
		getSpentPeriodFunc: func(
			context.Context,
			string,
			time.Time,
			time.Time,
		) (float64, error) {
			return 300, nil
		},
	}

	svc := newTestService(
		&mockBudgetRepository{},
		transactions,
		cache,
	)

	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)

	_, err := svc.GetReportSummary(testContext(), from, to)

	require.NoError(t, err)
	require.Equal(t, 1, transactions.categoryCallCount())
	require.Equal(t, 1, cache.setCalls)
}

func TestGetReportSummaryCacheWriteError(t *testing.T) {
	cache := newMockCache()
	cache.setErr = errTestRepository

	transactions := &mockTransactionRepository{
		getCategoriesFunc: func(context.Context) ([]string, error) {
			return []string{"Food"}, nil
		},
		getSpentPeriodFunc: func(
			context.Context,
			string,
			time.Time,
			time.Time,
		) (float64, error) {
			return 300, nil
		},
	}

	svc := newTestService(
		&mockBudgetRepository{},
		transactions,
		cache,
	)

	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)

	_, err := svc.GetReportSummary(testContext(), from, to)

	require.NoError(t, err)
	require.Equal(t, 1, transactions.categoryCallCount())
	require.Equal(t, 1, cache.setCalls)
}

func TestListBudgetsCacheUserIsolation(t *testing.T) {
	cache := newMockCache()

	budgets := &mockBudgetRepository{
		listBudgetsFunc: func(ctx context.Context) ([]d.Budget, error) {
			userID, _ := identity.UserIDFromContext(ctx)

			return []d.Budget{
				{
					Category: "User budget",
					Limit:    float64(userID) * 100,
				},
			}, nil
		},
	}

	svc := newTestService(
		budgets,
		&mockTransactionRepository{},
		cache,
	)

	ctx1 := identity.WithUserID(context.Background(), 1)
	ctx2 := identity.WithUserID(context.Background(), 2)

	first, err := svc.ListBudgets(ctx1)
	require.NoError(t, err)

	second, err := svc.ListBudgets(ctx2)
	require.NoError(t, err)

	require.Equal(t, 100.0, first[0].Limit)
	require.Equal(t, 200.0, second[0].Limit)

	require.Contains(t, cache.data, "budgets:all:1")
	require.Contains(t, cache.data, "budgets:all:2")
	require.Equal(t, 2, budgets.listCallCount())
}

func TestListBudgetsInvalidJSON(t *testing.T) {
	cache := newMockCache()
	cache.data["budgets:all:1"] = []byte("{invalid json")

	expected := []d.Budget{
		{Category: "Food", Limit: 1000},
	}

	budgets := &mockBudgetRepository{
		listBudgetsFunc: func(context.Context) ([]d.Budget, error) {
			return expected, nil
		},
	}

	svc := newTestService(
		budgets,
		&mockTransactionRepository{},
		cache,
	)

	result, err := svc.ListBudgets(testContext())

	require.NoError(t, err)
	require.Equal(t, expected, result)
	require.Equal(t, 1, budgets.listCallCount())
	require.Equal(t, 1, cache.setCalls)

	metrics := svc.CacheMetrics()
	require.Equal(t, uint64(0), metrics.Hits)
	require.Equal(t, uint64(0), metrics.Misses)
	require.Equal(t, uint64(1), metrics.ReadErrors)

	// Проверяем, что после запроса в кеше уже корректный JSON.
	cached, err := cache.Get(context.Background(), "budgets:all:1")
	require.NoError(t, err)

	var decoded []d.Budget
	require.NoError(t, json.Unmarshal(cached, &decoded))
	require.Equal(t, expected, decoded)
}

func TestGetReportSummaryInvalidJSON(t *testing.T) {
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)

	cache := newMockCache()

	cacheKey := "report:summary:1:" +
		from.UTC().Format(time.RFC3339Nano) + ":" +
		to.UTC().Format(time.RFC3339Nano)

	cache.data[cacheKey] = []byte("{invalid json")

	transactions := &mockTransactionRepository{
		getCategoriesFunc: func(context.Context) ([]string, error) {
			return []string{"Food"}, nil
		},
		getSpentPeriodFunc: func(
			context.Context,
			string,
			time.Time,
			time.Time,
		) (float64, error) {
			return 300, nil
		},
	}

	svc := newTestService(
		&mockBudgetRepository{},
		transactions,
		cache,
	)

	summary, err := svc.GetReportSummary(testContext(), from, to)

	require.NoError(t, err)
	require.Len(t, summary.Categories, 1)
	require.Equal(t, 300.0, summary.TotalExpenses)
	require.Equal(t, 1, transactions.categoryCallCount())
	require.Equal(t, 1, cache.setCalls)

	metrics := svc.CacheMetrics()
	require.Equal(t, uint64(0), metrics.Hits)
	require.Equal(t, uint64(0), metrics.Misses)
	require.Equal(t, uint64(1), metrics.ReadErrors)
}

func TestGetReportSummaryCacheSeparatesPeriods(t *testing.T) {
	cache := newMockCache()

	transactions := &mockTransactionRepository{
		getCategoriesFunc: func(context.Context) ([]string, error) {
			return []string{"Food"}, nil
		},
		getSpentPeriodFunc: func(
			_ context.Context,
			_ string,
			from time.Time,
			_ time.Time,
		) (float64, error) {
			if from.Month() == time.December {
				return 300, nil
			}
			return 150, nil
		},
	}

	svc := newTestService(
		&mockBudgetRepository{},
		transactions,
		cache,
	)

	decemberFrom := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	decemberTo := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)

	novemberFrom := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	novemberTo := time.Date(2026, 11, 30, 23, 59, 59, 0, time.UTC)

	december, err := svc.GetReportSummary(
		testContext(), decemberFrom, decemberTo,
	)
	require.NoError(t, err)

	november, err := svc.GetReportSummary(
		testContext(), novemberFrom, novemberTo,
	)
	require.NoError(t, err)

	require.Equal(t, 300.0, december.TotalExpenses)
	require.Equal(t, 150.0, november.TotalExpenses)

	require.Equal(t, 2, transactions.categoryCallCount())
	require.Equal(t, 2, cache.setCalls)
}

func TestAddTransactionInvalidatesReportCache(t *testing.T) {
	cache := newMockCache()
	cache.data["report:summary:1:old-period"] = []byte("cached report")

	budgets := &mockBudgetRepository{
		getBudgetFunc: func(context.Context, string) (d.Budget, error) {
			return d.Budget{}, d.ErrBudgetNotFound
		},
	}

	transactions := &mockTransactionRepository{}

	svc := newTestService(budgets, transactions, cache)

	_, err := svc.AddTransaction(testContext(), validTransaction())

	require.NoError(t, err)
	require.NotContains(t, cache.data, "report:summary:1:old-period")
}

func TestSetBudgetInvalidatesCache(t *testing.T) {
	cache := newMockCache()
	cache.data["budgets:all:1"] = []byte("cached budgets")
	cache.data["report:summary:1:old-period"] = []byte("cached report")

	svc := newTestService(
		&mockBudgetRepository{},
		&mockTransactionRepository{},
		cache,
	)

	err := svc.SetBudget(testContext(), d.Budget{
		Category: "Food",
		Limit:    1000,
	})

	require.NoError(t, err)
	require.NotContains(t, cache.data, "budgets:all:1")
	require.NotContains(t, cache.data, "report:summary:1:old-period")
}

func TestGetReportSummaryCacheUserIsolation(t *testing.T) {
	cache := newMockCache()

	transactions := &mockTransactionRepository{
		getCategoriesFunc: func(context.Context) ([]string, error) {
			return []string{"Food"}, nil
		},
		getSpentPeriodFunc: func(
			ctx context.Context,
			_ string,
			_ time.Time,
			_ time.Time,
		) (float64, error) {
			userID, ok := identity.UserIDFromContext(ctx)
			require.True(t, ok)

			return float64(userID) * 100, nil
		},
	}

	svc := newTestService(
		&mockBudgetRepository{},
		transactions,
		cache,
	)

	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)

	ctx1 := identity.WithUserID(context.Background(), 1)
	ctx2 := identity.WithUserID(context.Background(), 2)

	report1, err := svc.GetReportSummary(ctx1, from, to)
	require.NoError(t, err)

	report2, err := svc.GetReportSummary(ctx2, from, to)
	require.NoError(t, err)

	require.Equal(t, 100.0, report1.TotalExpenses)
	require.Equal(t, 200.0, report2.TotalExpenses)

	require.Len(t, cache.data, 2)
	require.Equal(t, 2, transactions.categoryCallCount())
	require.Equal(t, 2, transactions.periodCallCount())
	require.Equal(t, 2, cache.setCalls)
}
