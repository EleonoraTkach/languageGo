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

	"github.com/redis/go-redis/v9"
)

type LedgerService struct {
	budgets       d.BudgetRepository
	transactions  d.TransactionRepository
	redis         *redis.Client
	categoryLocks sync.Map
}

func NewLedgerService(
	budgets d.BudgetRepository,
	transactions d.TransactionRepository,
	redisClient *redis.Client,
) *LedgerService {
	return &LedgerService{
		budgets:       budgets,
		transactions:  transactions,
		redis:         redisClient,
		categoryLocks: sync.Map{},
	}
}

func (s *LedgerService) lockCategory(category string) func() {
	value, _ := s.categoryLocks.LoadOrStore(
		category,
		&sync.Mutex{},
	)

	mu := value.(*sync.Mutex)
	mu.Lock()

	return mu.Unlock
}

func (s *LedgerService) AddTransaction(
	ctx context.Context,
	tx d.Transaction,
) (d.Transaction, error) {
	if err := tx.Validate(); err != nil {
		return d.Transaction{}, err
	}

	unlock := s.lockCategory(tx.Category)
	defer unlock()

	if err := ctx.Err(); err != nil {
		return d.Transaction{}, err
	}

	budget, err := s.budgets.GetBudgetByCategory(ctx, tx.Category)
	if err != nil {
		if errors.Is(err, d.ErrBudgetNotFound) {
			return s.transactions.AddTransaction(ctx, tx)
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

	return s.transactions.AddTransaction(ctx, tx)
}

func (s *LedgerService) SetBudget(
	ctx context.Context,
	b d.Budget,
) error {
	if err := b.Validate(); err != nil {
		return err
	}

	unlock := s.lockCategory(b.Category)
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
			"budget limit %.2f is less than already spent amount %.2f for category %q",
			b.Limit,
			spent,
			b.Category,
		)
	}

	if err := s.budgets.SetBudget(ctx, b); err != nil {
		return fmt.Errorf("failed to upsert budget: %w", err)
	}

	// Инвалидируем кэш только текущего пользователя.
	if s.redis != nil {
		userID, ok := identity.UserIDFromContext(ctx)
		if ok {
			cacheKey := fmt.Sprintf("budgets:all:%d", userID)

			if err := s.redis.Del(ctx, cacheKey).Err(); err != nil {
				log.Printf("Redis budget cache invalidation error: %v", err)
			}
		}
	}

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

	// 1. Пробуем получить данные из Redis.
	if s.redis != nil {
		cached, err := s.redis.Get(ctx, cacheKey).Bytes()

		if err == nil {
			var budgets []d.Budget

			if err := json.Unmarshal(cached, &budgets); err == nil {
				log.Printf("Redis cache HIT: %s", cacheKey)
				return budgets, nil
			}

			log.Printf("Redis cache contains invalid JSON: %s", cacheKey)
			_ = s.redis.Del(ctx, cacheKey).Err()

		} else if !errors.Is(err, redis.Nil) {
			log.Printf("Redis cache read error: %v", err)
		}
	}

	// 2. Cache MISS — получаем данные из PostgreSQL.
	budgets, err := s.budgets.ListBudgets(ctx)
	if err != nil {
		return nil, err
	}

	// 3. Сохраняем результат в Redis на 20 секунд.
	if s.redis != nil {
		data, err := json.Marshal(budgets)
		if err != nil {
			log.Printf("Redis cache marshal error: %v", err)
			return budgets, nil
		}

		if err := s.redis.Set(
			ctx,
			cacheKey,
			data,
			20*time.Second,
		).Err(); err != nil {
			log.Printf("Redis cache write error: %v", err)
		} else {
			log.Printf("Redis cache MISS: %s", cacheKey)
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
		from.Format("2006-01-02"),
		to.Format("2006-01-02"),
	)

	// Пробуем получить отчёт из Redis.
	if s.redis != nil {
		cached, err := s.redis.Get(ctx, cacheKey).Bytes()

		if err == nil {
			var summary d.ReportSummaryBudget

			if err := json.Unmarshal(cached, &summary); err == nil {
				log.Printf("Redis report cache HIT: %s", cacheKey)
				return summary, nil
			}

			log.Printf("Redis report cache contains invalid JSON: %v", err)
			_ = s.redis.Del(ctx, cacheKey).Err()

		} else if !errors.Is(err, redis.Nil) {
			log.Printf("Redis report cache read error: %v", err)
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

	// Heartbeat.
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

	// Параллельно рассчитываем расходы по категориям.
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

	// Останавливаем heartbeat.
	close(heartbeatDone)
	<-heartbeatStopped

	if err := ctx.Err(); err != nil {
		return d.ReportSummaryBudget{}, err
	}

	// Проверяем реальные ошибки.
	for _, err := range errs {
		if err != nil &&
			!errors.Is(err, context.Canceled) &&
			!errors.Is(err, context.DeadlineExceeded) {
			return d.ReportSummaryBudget{}, fmt.Errorf(
				"failed to calculate report: %w", err,
			)
		}
	}

	// Проверяем отменённые операции.
	for _, err := range errs {
		if err != nil {
			return d.ReportSummaryBudget{}, fmt.Errorf(
				"report calculation interrupted: %w", err,
			)
		}
	}

	// Формируем отчёт.
	for i, category := range categories {
		spent := results[i]

		// Получаем бюджет категории.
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

	// Сохраняем отчёт в Redis на 30 секунд.
	if s.redis != nil {
		data, err := json.Marshal(summary)

		if err != nil {
			log.Printf("Redis report cache marshal error: %v", err)
		} else {
			if err := s.redis.Set(
				ctx,
				cacheKey,
				data,
				30*time.Second,
			).Err(); err != nil {
				log.Printf("Redis report cache write error: %v", err)
			} else {
				log.Printf("Redis report cache MISS: %s", cacheKey)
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

	// Workers
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()

			for job := range jobs {
				// Не начинаем новую обработку,
				// если запрос уже отменён.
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

	// Collector — единственное место,
	// где изменяется summary.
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

	// Отправляем задания.
sendJobs:
	for i, transaction := range transactions {
		select {
		case <-ctx.Done():
			// Отмечаем не отправленные задания
			// как отклонённые из-за отмены.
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

	// Закрываем jobs после отправки всех заданий.
	close(jobs)

	// Ждём завершения всех workers.
	wg.Wait()

	// Workers больше не отправляют результаты.
	close(results)

	// Ждём, пока collector обработает results.
	<-collectorDone

	// Ошибки могут прийти в произвольном порядке.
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

	// Заголовки CSV.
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

	// Записываем транзакции.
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
