package importer

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"smart_budget/internal/app/finance"
	domain "smart_budget/internal/domain/finance"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	OperationsPageLimit = 100
	SortOccurredAt      = "occurredAt"
	SortAmount          = "amount"
	SortCategory        = "category"
	OrderAscending      = "asc"
	OrderDescending     = "desc"
	Uncategorized       = "uncategorized"
)

var (
	ErrOperationNotFound = errors.New("operation_not_found")
	ErrUnknownCategory   = errors.New("unknown_category")
	ErrInvalidCursor     = errors.New("invalid_cursor")
	ErrExpenseOverflow   = errors.New("expense_overflow")
)

type Category struct {
	ID    string `json:"id" example:"groceries"`
	Name  string `json:"name" example:"Супермаркеты"`
	Color string `json:"color" example:"#16A34A"`
}

type OperationQuery struct {
	Month      string
	CategoryID string
	Sort       string
	Order      string
	Limit      int32
	Cursor     string
	Ignored    *bool
}

type operationCursor struct {
	Scope         [sha256.Size]byte
	ID            string
	Time          time.Time
	Amount        int64
	CategoryName  string
	Uncategorized bool
}

type CategoryExpense struct {
	CategoryID *string `json:"categoryId" extensions:"x-nullable" example:"groceries"`
	Amount     string  `json:"amount" example:"125000"`
}

type MonthlyExpenses struct {
	Month    string            `json:"month" example:"2026-11"`
	Currency string            `json:"currency" example:"RUB"`
	Total    string            `json:"total" example:"125000"`
	Items    []CategoryExpense `json:"items"`
}

func (s *Service) ListCategories(ctx context.Context) ([]Category, error) {
	rows, err := s.store.ListCategories(ctx)
	if err != nil {
		return nil, err
	}

	categories := make([]Category, 0, len(rows))

	for _, row := range rows {
		categories = append(categories, Category(row))
	}

	return categories, nil
}

func (s *Service) ListOperations(ctx context.Context, userID string) ([]Operation, error) {
	rows, _, err := s.OperationsPage(ctx, userID, OperationQuery{Sort: SortOccurredAt, Order: OrderDescending, Limit: OperationsPageLimit})

	return rows, err
}

func (s *Service) OperationsPage(ctx context.Context, userID string, query OperationQuery) ([]Operation, *string, error) {
	q := s.store
	scopeFields := []string{userID, query.Month, query.CategoryID, query.Sort, query.Order}
	if query.Ignored != nil {
		scopeFields = append(scopeFields, strconv.FormatBool(*query.Ignored))
	}

	scopeJSON, err := json.Marshal(scopeFields)
	if err != nil {
		return nil, nil, err
	}

	scope := sha256.Sum256(scopeJSON)

	var cursor operationCursor

	if query.Cursor != "" {
		payload, err := base64.RawURLEncoding.DecodeString(query.Cursor)
		if err != nil || json.Unmarshal(payload, &cursor) != nil ||
			cursor.Scope != scope || cursor.ID == "" || cursor.Time.IsZero() ||
			strings.ContainsRune(cursor.ID, 0) || strings.ContainsRune(cursor.CategoryName, 0) {
			return nil, nil, ErrInvalidCursor
		}
	}

	var month *time.Time

	if query.Month != "" {
		date, err := time.Parse(domain.MonthLayout, query.Month)
		if err != nil {
			return nil, nil, err
		}

		month = &date
	}

	if query.CategoryID != "" && query.CategoryID != Uncategorized {
		if err := requireCategory(ctx, q, query.CategoryID); err != nil {
			return nil, nil, err
		}
	}

	rows, err := q.ListOperations(ctx, finance.ListOperationsParams{
		UserID: userID, Month: month, CategoryFilter: query.CategoryID, Ignored: query.Ignored,
		SortBy: query.Sort, Ascending: query.Order == OrderAscending, PageSize: query.Limit + 1,
		AfterID: cursor.ID, AfterTime: cursor.Time, AfterAmount: cursor.Amount,
		AfterName: cursor.CategoryName, AfterUncategorized: cursor.Uncategorized,
	})
	if err != nil {
		return nil, nil, err
	}

	var next *string

	if len(rows) > int(query.Limit) {
		rows = rows[:query.Limit]
		last := rows[len(rows)-1]
		payload, err := json.Marshal(operationCursor{
			Scope: scope, ID: last.Operation.ID, Time: last.Operation.OccurredAt.UTC(),
			Amount: last.Operation.AmountKopecks, CategoryName: last.CategoryName,
			Uncategorized: last.Operation.CategoryID == nil,
		})
		if err != nil {
			return nil, nil, err
		}

		token := base64.RawURLEncoding.EncodeToString(payload)
		next = &token
	}

	operations := make([]Operation, 0, len(rows))

	for _, row := range rows {
		operations = append(operations, operationFromRow(row.Operation))
	}

	return operations, next, nil
}

func (s *Service) ExpensesByCategory(ctx context.Context, userID string, month time.Time) (MonthlyExpenses, error) {
	rows, err := s.store.GetExpensesByCategory(ctx, userID, month)
	if err != nil {
		return MonthlyExpenses{}, err
	}

	result := MonthlyExpenses{Month: month.Format(domain.MonthLayout), Currency: domain.CurrencyRUB, Total: "0", Items: make([]CategoryExpense, 0, len(rows))}
	if len(rows) == 0 {
		return result, nil
	}

	// Группы положительны, поэтому предел для итога покрывает и суммы отдельных групп.
	result.Total = rows[0].Total
	if _, err := strconv.ParseInt(result.Total, 10, 64); err != nil {
		return MonthlyExpenses{}, ErrExpenseOverflow
	}

	for _, row := range rows {
		result.Items = append(result.Items, CategoryExpense{CategoryID: row.CategoryID, Amount: row.Amount})
	}

	return result, nil
}

type categoryChecker interface {
	CategoryExists(context.Context, string) (bool, error)
}

func requireCategory(ctx context.Context, q categoryChecker, id string) error {
	if !utf8.ValidString(id) || strings.ContainsRune(id, 0) {
		return ErrUnknownCategory
	}

	exists, err := q.CategoryExists(ctx, id)
	if err != nil {
		return err
	}

	if !exists {
		return ErrUnknownCategory
	}

	return nil
}

func categoryAudit(id *string, manual bool) any {
	return struct {
		CategoryID *string `json:"categoryId"`
		Manual     bool    `json:"manual"`
	}{id, manual}
}

func operationFromRow(row domain.Operation) Operation {
	return Operation{
		ID: row.ID, ExternalID: row.ExternalID, OccurredAt: row.OccurredAt.UTC(),
		Month: row.Month.Format(domain.MonthLayout), Amount: strconv.FormatInt(row.AmountKopecks, 10),
		Currency: row.Currency, Merchant: row.Merchant, MCC: row.MCC, ImportID: row.ImportID, Source: row.Source, Ignored: row.Ignored,
		CreatedAt: row.CreatedAt.UTC(), CategoryID: row.CategoryID,
	}
}
