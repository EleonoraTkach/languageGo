package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sort"
	"strconv"
	"sync"
	"time"

	d "ledger/internal/domain"
	"ledger/internal/identity"
)

type LedgerService struct {
	budgets       d.BudgetRepository
	transactions  d.TransactionRepository
	cache         Cache
	categoryLocks sync.Map
	cacheMetrics  cacheMetrics
}

func NewLedgerService(
	budgets d.BudgetRepository,
	transactions d.TransactionRepository,
	cache Cache,
) *LedgerService {
	return &LedgerService{
		budgets:       budgets,
		transactions:  transactions,
		cache:         cache,
		categoryLocks: sync.Map{},
	}
}

func (s *LedgerService) lockCategory(
	ctx context.Context,
	category string,
) func() {
	userID, _ := identity.UserIDFromContext(ctx)

	key := fmt.Sprintf("%d:%s", userID, category)

	value, _ := s.categoryLocks.LoadOrStore(
		key,
		&sync.Mutex{},
	)

	mu := value.(*sync.Mutex)
	mu.Lock()

	return mu.Unlock
}

func (s *LedgerService) CacheMetrics() CacheMetricsSnapshot {
	return s.cacheMetrics.Snapshot()
}

func (s *LedgerService) invalidateUserReports(ctx context.Context) {
	if s.cache == nil {
		return
	}

	userID, ok := identity.UserIDFromContext(ctx)
	if !ok {
		log.Printf("Report cache invalidation skipped: user ID missing")
		return
	}

	reportsPrefix := fmt.Sprintf("report:summary:%d:", userID)
	if err := s.cache.DeleteByPrefix(ctx, reportsPrefix); err != nil {
		s.cacheMetrics.writeErrors.Add(1)
		log.Printf("Report cache invalidation error: %v", err)
	}
}

func (s *LedgerService) AddTransaction(
	ctx context.Context,
	tx d.Transaction,
) (d.Transaction, error) {
	if err := tx.Validate(); err != nil {
		return d.Transaction{}, err
	}

	unlock := s.lockCategory(ctx, tx.Category)
	defer unlock()

	if err := ctx.Err(); err != nil {
		return d.Transaction{}, err
	}

	budget, err := s.budgets.GetBudgetByCategory(ctx, tx.Category)
	if err != nil {
		if errors.Is(err, d.ErrBudgetNotFound) {
			created, err := s.transactions.AddTransaction(ctx, tx)
			if err != nil {
				return d.Transaction{}, err
			}

			s.invalidateUserReports(ctx)
			return created, nil
		}

		return d.Transaction{}, fmt.Errorf(
			"failed to get budget: %w",
			err,
		)
	}

	spent, err := s.transactions.GetSpentByCategory(ctx, tx.Category)
	if err != nil {
		return d.Transaction{}, fmt.Errorf(
			"failed to calculate expenses: %w",
			err,
		)
	}

	if spent+tx.Amount > budget.Limit {
		return d.Transaction{}, d.ErrBudgetExceeded
	}

	created, err := s.transactions.AddTransaction(ctx, tx)
	if err != nil {
		return d.Transaction{}, err
	}

	s.invalidateUserReports(ctx)
	return created, nil
}

func (s *LedgerService) SetBudget(
	ctx context.Context,
	b d.Budget,
) error {
	if err := b.Validate(); err != nil {
		return err
	}

	unlock := s.lockCategory(ctx, b.Category)
	defer unlock()

	spent, err := s.transactions.GetSpentByCategory(ctx, b.Category)
	if err != nil {
		return fmt.Errorf(
			"failed to get spent amount for category %q: %w",
			b.Category,
			err,
		)
	}

	if spent > b.Limit {
		return fmt.Errorf(
			"%w: budget limit %.2f is less than already spent amount %.2f for category %q",
			d.ErrBudgetExceeded,
			b.Limit,
			spent,
			b.Category,
		)
	}

	if err := s.budgets.SetBudget(ctx, b); err != nil {
		return fmt.Errorf("failed to upsert budget: %w", err)
	}

	if s.cache != nil {
		userID, ok := identity.UserIDFromContext(ctx)
		if ok {
			cacheKey := fmt.Sprintf("budgets:all:%d", userID)

			if err := s.cache.Delete(ctx, cacheKey); err != nil {
				s.cacheMetrics.writeErrors.Add(1)
				log.Printf("Budget cache invalidation error: %v", err)
			}
		}
	}

	s.invalidateUserReports(ctx)

	metrics := s.CacheMetrics()

	log.Printf(
		"Cache metrics: hits=%d misses=%d readErrors=%d writeErrors=%d",
		metrics.Hits,
		metrics.Misses,
		metrics.ReadErrors,
		metrics.WriteErrors,
	)

	return nil

}

func (s *LedgerService) GetBudget(
	ctx context.Context,
	category string,
) (d.Budget, error) {
	return s.budgets.GetBudgetByCategory(ctx, category)
}

func (s *LedgerService) ListBudgets(
	ctx context.Context,
) ([]d.Budget, error) {
	userID, ok := identity.UserIDFromContext(ctx)
	if !ok {
		return nil, errors.New("user ID missing from context")
	}

	cacheKey := fmt.Sprintf("budgets:all:%d", userID)

	if s.cache != nil {
		cached, err := s.cache.Get(ctx, cacheKey)

		if err == nil {
			var budgets []d.Budget

			if err := json.Unmarshal(cached, &budgets); err == nil {
				s.cacheMetrics.hits.Add(1)
				log.Printf("Redis cache HIT: %s", cacheKey)
				return budgets, nil
			}

			s.cacheMetrics.readErrors.Add(1)
			log.Printf("Budget cache contains invalid JSON: %s", cacheKey)

			if err := s.cache.Delete(ctx, cacheKey); err != nil {
				s.cacheMetrics.writeErrors.Add(1)
				log.Printf("Budget cache cleanup error: %v", err)
			}

		} else if errors.Is(err, ErrCacheMiss) {
			s.cacheMetrics.misses.Add(1)
			log.Printf("Redis cache MISS: %s", cacheKey)
		} else {
			s.cacheMetrics.readErrors.Add(1)
			log.Printf("Redis cache read error: %v", err)
		}
	}

	budgets, err := s.budgets.ListBudgets(ctx)
	if err != nil {
		return nil, err
	}

	if s.cache != nil {
		data, err := json.Marshal(budgets)
		if err != nil {
			log.Printf("Budget cache marshal error: %v", err)
			return budgets, nil
		}

		if err := s.cache.Set(ctx, cacheKey, data, 20*time.Second); err != nil {
			s.cacheMetrics.writeErrors.Add(1)
			log.Printf("Budget cache write error: %v", err)
		}
	}
	return budgets, nil
}

func (s *LedgerService) ListTransactions(
	ctx context.Context,
) ([]d.Transaction, error) {
	return s.transactions.ListTransactions(ctx)
}

func calculateBudgetUsage(spent, budget float64) float64 {
	if budget <= 0 {
		return 0
	}

	return spent / budget * 100
}

func (s *LedgerService) GetReportSummary(
	ctx context.Context,
	from time.Time,
	to time.Time,
) (d.ReportSummaryBudget, error) {

	if err := ctx.Err(); err != nil {
		return d.ReportSummaryBudget{}, err
	}

	userID, ok := identity.UserIDFromContext(ctx)
	if !ok {
		return d.ReportSummaryBudget{}, errors.New("user ID missing from context")
	}

	cacheKey := fmt.Sprintf(
		"report:summary:%d:%s:%s",
		userID,
		from.UTC().Format(time.RFC3339Nano),
		to.UTC().Format(time.RFC3339Nano),
	)

	if s.cache != nil {
		cached, err := s.cache.Get(ctx, cacheKey)

		if err == nil {
			var summary d.ReportSummaryBudget

			if err := json.Unmarshal(cached, &summary); err == nil {
				s.cacheMetrics.hits.Add(1)
				log.Printf("Redis report cache HIT: %s", cacheKey)
				return summary, nil
			}

			s.cacheMetrics.readErrors.Add(1)
			log.Printf("Report cache contains invalid JSON: %s", cacheKey)

			if err := s.cache.Delete(ctx, cacheKey); err != nil {
				s.cacheMetrics.writeErrors.Add(1)
				log.Printf("Report cache cleanup error: %v", err)
			}

		} else if errors.Is(err, ErrCacheMiss) {
			s.cacheMetrics.misses.Add(1)
			log.Printf("Redis cache MISS: %s", cacheKey)
		} else {
			s.cacheMetrics.readErrors.Add(1)
			log.Printf("Redis cache read error: %v", err)
		}
	}

	categories, err := s.transactions.GetCategories(ctx)
	if err != nil {
		return d.ReportSummaryBudget{}, fmt.Errorf(
			"failed to get categories: %w", err,
		)
	}

	if err := ctx.Err(); err != nil {
		return d.ReportSummaryBudget{}, err
	}

	summary := d.ReportSummaryBudget{
		Categories: make([]d.CategoryReportBudget, 0, len(categories)),
	}

	if len(categories) == 0 {
		return summary, nil
	}

	results := make([]float64, len(categories))
	errs := make([]error, len(categories))

	workCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	heartbeatDone := make(chan struct{})
	heartbeatStopped := make(chan struct{})

	go func() {
		defer close(heartbeatStopped)

		ticker := time.NewTicker(400 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				log.Println("Report calculation is in progress...")

			case <-workCtx.Done():
				return

			case <-heartbeatDone:
				return
			}
		}
	}()

	var wg sync.WaitGroup

	for i, category := range categories {
		wg.Add(1)

		go func(i int, category string) {
			defer wg.Done()

			if err := workCtx.Err(); err != nil {
				errs[i] = err
				return
			}

			total, err := s.transactions.GetSpentByCategoryAndPeriod(
				workCtx,
				category,
				from,
				to,
			)

			if err != nil {
				errs[i] = err
				cancel()
				return
			}

			results[i] = total
		}(i, category)
	}

	wg.Wait()

	close(heartbeatDone)
	<-heartbeatStopped

	if err := ctx.Err(); err != nil {
		return d.ReportSummaryBudget{}, err
	}

	for _, err := range errs {
		if err != nil &&
			!errors.Is(err, context.Canceled) &&
			!errors.Is(err, context.DeadlineExceeded) {
			return d.ReportSummaryBudget{}, fmt.Errorf(
				"failed to calculate report: %w", err,
			)
		}
	}

	for _, err := range errs {
		if err != nil {
			return d.ReportSummaryBudget{}, fmt.Errorf(
				"report calculation interrupted: %w", err,
			)
		}
	}

	for i, category := range categories {
		spent := results[i]

		budget, err := s.budgets.GetBudgetByCategory(ctx, category)

		var budgetLimit float64
		var budgetUsage float64

		if err != nil {
			if !errors.Is(err, d.ErrBudgetNotFound) {
				return d.ReportSummaryBudget{}, fmt.Errorf(
					"failed to get budget for category %q: %w",
					category,
					err,
				)
			}
		} else {
			budgetLimit = budget.Limit
			budgetUsage = calculateBudgetUsage(spent, budgetLimit)
		}

		summary.Categories = append(
			summary.Categories,
			d.CategoryReportBudget{
				Category:    category,
				BudgetLimit: budgetLimit,
				Spent:       spent,
				BudgetUsage: budgetUsage,
			},
		)

		summary.TotalExpenses += spent
	}

	if s.cache != nil {
		data, err := json.Marshal(summary)

		if err != nil {
			log.Printf("Report cache marshal error: %v", err)
		} else {
			if err := s.cache.Set(ctx, cacheKey, data, 30*time.Second); err != nil {
				s.cacheMetrics.writeErrors.Add(1)
				log.Printf("Report cache write error: %v", err)
			}
		}
	}

	return summary, nil
}

type importJob struct {
	index       int
	transaction d.Transaction
}

type importResult struct {
	index int
	err   error
}

func (s *LedgerService) ImportTransactions(
	ctx context.Context,
	transactions []d.Transaction,
	workers int,
) (d.ImportSummary, error) {
	summary := d.ImportSummary{
		Errors: make([]d.ImportError, 0),
	}

	if err := ctx.Err(); err != nil {
		return summary, err
	}

	if len(transactions) == 0 {
		return summary, nil
	}

	if workers <= 0 {
		workers = 1
	}

	if workers > len(transactions) {
		workers = len(transactions)
	}

	jobs := make(chan importJob)
	results := make(chan importResult, len(transactions))

	var wg sync.WaitGroup
	wg.Add(workers)

	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()

			for job := range jobs {

				if err := ctx.Err(); err != nil {
					results <- importResult{
						index: job.index,
						err:   err,
					}
					continue
				}

				_, err := s.AddTransaction(
					ctx,
					job.transaction,
				)

				results <- importResult{
					index: job.index,
					err:   err,
				}
			}
		}()
	}

	collectorDone := make(chan struct{})

	go func() {
		defer close(collectorDone)

		for result := range results {
			if result.err != nil {
				summary.Rejected++

				summary.Errors = append(
					summary.Errors,
					d.ImportError{
						Index:   result.index,
						Message: result.err.Error(),
					},
				)

				continue
			}

			summary.Accepted++
		}
	}()

sendJobs:
	for i, transaction := range transactions {
		select {
		case <-ctx.Done():

			for j := i; j < len(transactions); j++ {
				results <- importResult{
					index: j,
					err:   ctx.Err(),
				}
			}

			break sendJobs

		case jobs <- importJob{
			index:       i,
			transaction: transaction,
		}:
		}
	}

	close(jobs)

	wg.Wait()

	close(results)
	<-collectorDone

	sort.Slice(summary.Errors, func(i, j int) bool {
		return summary.Errors[i].Index <
			summary.Errors[j].Index
	})

	if err := ctx.Err(); err != nil {
		return summary, err
	}

	return summary, nil
}

func (s *LedgerService) ExportTransactions(
	ctx context.Context,
) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	transactions, err := s.transactions.ListTransactions(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to get transactions for export: %w",
			err,
		)
	}

	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)

	header := []string{
		"id",
		"amount",
		"category",
		"description",
		"date",
	}

	if err := writer.Write(header); err != nil {
		return nil, fmt.Errorf(
			"failed to write CSV header: %w",
			err,
		)
	}

	for _, tx := range transactions {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		record := []string{
			strconv.Itoa(tx.ID),
			strconv.FormatFloat(tx.Amount, 'f', 2, 64),
			tx.Category,
			tx.Description,
			tx.Date.Format(time.RFC3339),
		}

		if err := writer.Write(record); err != nil {
			return nil, fmt.Errorf(
				"failed to write CSV record: %w",
				err,
			)
		}
	}

	writer.Flush()

	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf(
			"failed to flush CSV: %w",
			err,
		)
	}

	return buffer.Bytes(), nil
}
