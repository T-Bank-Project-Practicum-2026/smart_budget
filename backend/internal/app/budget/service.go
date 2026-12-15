package budget

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"smart_budget/internal/app/finance"
	domain "smart_budget/internal/domain/finance"
	"smart_budget/internal/domain/push"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Summary struct {
	Month         string         `json:"month"`
	Currency      string         `json:"currency"`
	Plan          *Plan          `json:"plan"`
	ActualKopecks string         `json:"actualKopecks"`
	IncomeKopecks string         `json:"incomeKopecks"`
	Items         []CategoryFact `json:"items"`
	Top           []CategoryFact `json:"top"`
}

type CategoryFact struct {
	CategoryID       *string `json:"categoryId" extensions:"x-nullable"`
	ActualKopecks    string  `json:"actualKopecks"`
	IncomeKopecks    string  `json:"incomeKopecks"`
	LimitKopecks     *string `json:"limitKopecks" extensions:"x-nullable"`
	RemainingKopecks *string `json:"remainingKopecks" extensions:"x-nullable"`
	Unplanned        bool    `json:"unplanned"`
}

type Store interface {
	BeginBudget(context.Context) (finance.BudgetTransaction, error)
	BeginBudgetRead(context.Context) (finance.BudgetSnapshot, error)
}

type Service struct {
	store Store
}

func New(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) Get(ctx context.Context, userID string, month time.Time) (Summary, error) {
	tx, err := s.store.BeginBudgetRead(ctx)
	if err != nil {
		return Summary{}, err
	}

	defer func() { _ = tx.Rollback(ctx) }()

	return readSummary(ctx, tx, userID, month)
}

func (s *Service) Save(ctx context.Context, userID string, month time.Time, input Input) (Summary, error) {
	income, limits, err := domain.AllocateBudget(input.PlannedIncomeKopecks, input.Mode, input.Limits)
	if err != nil {
		return Summary{}, err
	}

	tx, err := s.store.BeginBudget(ctx)
	if err != nil {
		return Summary{}, err
	}

	defer func() { _ = tx.Rollback(ctx) }()

	q := tx
	timezone, err := q.GetUserTimezone(ctx, userID)
	if err != nil {
		return Summary{}, err
	}

	if err := tx.LockPeriods(ctx, userID, timezone, month); err != nil {
		return Summary{}, err
	}

	old, err := readPlan(ctx, q, userID, month)
	if err != nil {
		return Summary{}, err
	}

	for _, limit := range limits {
		if strings.ContainsRune(limit.CategoryID, 0) {
			return Summary{}, ErrUnknownCategory
		}

		exists, err := q.CategoryExists(ctx, limit.CategoryID)
		if err != nil {
			return Summary{}, err
		}

		if !exists {
			return Summary{}, ErrUnknownCategory
		}
	}

	if err := q.SaveBudget(ctx, finance.SaveBudgetParams{UserID: userID, Month: month, PlannedIncomeKopecks: income, Mode: input.Mode}); err != nil {
		return Summary{}, err
	}

	if err := q.DeleteBudgetLimits(ctx, userID, month); err != nil {
		return Summary{}, err
	}

	for _, limit := range limits {
		if err := q.InsertBudgetLimit(ctx, finance.InsertBudgetLimitParams{
			UserID: userID, Month: month, CategoryID: limit.CategoryID, LimitKopecks: limit.LimitKopecks, ShareBps: limit.ShareBps,
		}); err != nil {
			return Summary{}, err
		}
	}

	result, err := readSummary(ctx, q, userID, month)
	if err != nil {
		return Summary{}, err
	}

	oldValue, err := json.Marshal(old)
	if err != nil {
		return Summary{}, err
	}

	newValue, err := json.Marshal(result.Plan)
	if err != nil {
		return Summary{}, err
	}

	if string(oldValue) != string(newValue) {
		if err := q.CreateAuditEntry(ctx, domain.AuditEntry{
			ID: uuid.NewString(), UserID: userID, ActorID: userID, EntityType: "budget",
			EntityID: result.Month, Action: "budget.saved", OldValue: oldValue, NewValue: newValue,
		}); err != nil {
			return Summary{}, err
		}
	}

	if err := CheckThresholds(ctx, q, userID, month); err != nil {
		return Summary{}, err
	}

	return result, tx.Commit(ctx)
}

func readPlan(ctx context.Context, q finance.BudgetReader, userID string, month time.Time) (*Plan, error) {
	stored, err := q.GetBudget(ctx, userID, month)
	if errors.Is(err, finance.ErrNotFound) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	rows, err := q.ListBudgetLimits(ctx, userID, month)
	if err != nil {
		return nil, err
	}

	plan := &Plan{PlannedIncomeKopecks: strconv.FormatInt(stored.PlannedIncomeKopecks, 10), Mode: stored.Mode, Limits: make([]Limit, 0, len(rows))}

	for _, row := range rows {
		limit := Limit{CategoryID: row.CategoryID, LimitKopecks: strconv.FormatInt(row.LimitKopecks, 10)}
		limit.ShareBps = row.ShareBps

		plan.Limits = append(plan.Limits, limit)
	}

	return plan, nil
}

func readSummary(ctx context.Context, q finance.BudgetReader, userID string, month time.Time) (Summary, error) {
	plan, err := readPlan(ctx, q, userID, month)
	if err != nil {
		return Summary{}, err
	}

	rows, err := q.GetExpensesByCategory(ctx, userID, month)
	if err != nil {
		return Summary{}, err
	}

	incomeRows, err := q.GetIncomesByCategory(ctx, userID, month)
	if err != nil {
		return Summary{}, err
	}

	result := Summary{
		Month:         month.Format(domain.MonthLayout),
		Currency:      domain.CurrencyRUB,
		Plan:          plan,
		ActualKopecks: "0",
		IncomeKopecks: "0",
		Items:         []CategoryFact{},
		Top:           []CategoryFact{},
	}

	if len(rows) > 0 {
		result.ActualKopecks = rows[0].Total
		if _, err := domain.ParseKopecks(result.ActualKopecks); err != nil {
			return Summary{}, ErrExpenseOverflow
		}
	}

	if len(incomeRows) > 0 {
		result.IncomeKopecks = incomeRows[0].Total
	}

	incomeByCat := make(map[string]string)

	var uncategorizedIncome string

	for _, inc := range incomeRows {
		if inc.CategoryID == nil {
			uncategorizedIncome = inc.Amount
		} else {
			incomeByCat[*inc.CategoryID] = inc.Amount
		}
	}

	byCategory := make(map[string]string)

	if plan != nil {
		for _, limit := range plan.Limits {
			byCategory[limit.CategoryID] = limit.LimitKopecks
		}
	}

	for _, row := range rows {
		var limit string

		category := row.CategoryID

		if category != nil {
			limit = byCategory[*category]
			delete(byCategory, *category)
		}

		item := categoryFact(category, row.Amount, limit)

		if category == nil {
			if uncategorizedIncome != "" {
				item.IncomeKopecks = uncategorizedIncome
				uncategorizedIncome = ""
			}
		} else if incAmt, ok := incomeByCat[*category]; ok {
			item.IncomeKopecks = incAmt

			delete(incomeByCat, *category)
		}

		result.Items = append(result.Items, item)

		if category != nil {
			result.Top = append(result.Top, item)
		}
	}

	if plan != nil {
		for _, limit := range plan.Limits {
			if _, missing := byCategory[limit.CategoryID]; missing {
				item := categoryFact(&limit.CategoryID, "0", limit.LimitKopecks)

				if incAmt, ok := incomeByCat[limit.CategoryID]; ok {
					item.IncomeKopecks = incAmt

					delete(incomeByCat, limit.CategoryID)
				}

				result.Items = append(result.Items, item)
			}
		}
	}

	for _, inc := range incomeRows {
		if inc.CategoryID == nil {
			if uncategorizedIncome != "" {
				item := categoryFact(nil, "0", "")
				item.IncomeKopecks = uncategorizedIncome

				result.Items = append(result.Items, item)
			}
		} else if incAmt, ok := incomeByCat[*inc.CategoryID]; ok {
			catID := *inc.CategoryID
			item := categoryFact(&catID, "0", "")
			item.IncomeKopecks = incAmt

			result.Items = append(result.Items, item)

			delete(incomeByCat, catID)
		}
	}

	return result, nil
}

func categoryFact(id *string, actual, limit string) CategoryFact {
	item := CategoryFact{CategoryID: id, ActualKopecks: actual, IncomeKopecks: "0", Unplanned: actual != "0" && (limit == "" || limit == "0")}
	if limit != "" {
		// Общий расход проверен на переполнение, поэтому отдельная группа тоже помещается в int64.
		spent, _ := strconv.ParseInt(actual, 10, 64)
		planned, _ := strconv.ParseInt(limit, 10, 64)
		remaining := strconv.FormatInt(planned-spent, 10)
		item.LimitKopecks = &limit
		item.RemainingKopecks = &remaining
	}

	return item
}

// CheckThresholds runs inside a transaction holding all listed ledger periods.
func CheckThresholds(ctx context.Context, q finance.ThresholdStore, userID string, months ...time.Time) error {
	if len(months) == 0 {
		return nil
	}

	rows, err := q.ReachedBudgetThresholds(ctx, userID, months)
	if err != nil {
		return err
	}

	for _, row := range rows {
		month := row.Month.Format(domain.MonthLayout)
		key := month + "/" + row.CategoryID + "/" + strconv.Itoa(int(row.Threshold))
		event := push.Event{
			ID: uuid.NewString(), UserID: userID, Title: "Лимит расходов",
			Body:      fmt.Sprintf("Категория «%s»: достигнуто %d%% лимита за %s.", row.Name, row.Threshold, month),
			CreatedAt: time.Now().UTC(),
		}
		if err := q.QueueBudgetNotification(ctx, key, event); err != nil {
			return err
		}
	}

	return nil
}
