package importer

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"smart_budget/internal/db/apidb"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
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
}

type operationCursor struct {
	Scope         [32]byte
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
	rows, err := apidb.New(s.db).ListCategories(ctx)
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
	rows, _, err := s.OperationsPage(ctx, userID, OperationQuery{Sort: "occurredAt", Order: "desc", Limit: 100})

	return rows, err
}

func (s *Service) OperationsPage(ctx context.Context, userID string, query OperationQuery) ([]Operation, *string, error) {
	q := apidb.New(s.db)
	scopeJSON, err := json.Marshal([]string{userID, query.Month, query.CategoryID, query.Sort, query.Order})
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

	var month pgtype.Date

	if query.Month != "" {
		date, err := time.Parse("2006-01", query.Month)
		if err != nil {
			return nil, nil, err
		}

		month = pgtype.Date{Time: date, Valid: true}
	}

	if query.CategoryID != "" && query.CategoryID != "uncategorized" {
		if err := requireCategory(ctx, q, query.CategoryID); err != nil {
			return nil, nil, err
		}
	}

	rows, err := q.ListOperations(ctx, apidb.ListOperationsParams{
		UserID: userID, Month: month, CategoryFilter: query.CategoryID,
		SortBy: query.Sort, Ascending: query.Order == "asc", PageSize: query.Limit + 1,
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
			Scope: scope, ID: last.AppOperation.ID, Time: last.AppOperation.OccurredAt.UTC(),
			Amount: last.AppOperation.AmountKopecks, CategoryName: last.CategoryName,
			Uncategorized: !last.AppOperation.CategoryID.Valid,
		})
		if err != nil {
			return nil, nil, err
		}

		token := base64.RawURLEncoding.EncodeToString(payload)
		next = &token
	}

	operations := make([]Operation, 0, len(rows))

	for _, row := range rows {
		operations = append(operations, operationFromRow(row.AppOperation))
	}

	return operations, next, nil
}

func (s *Service) ChangeOperationCategory(ctx context.Context, userID, id string, categoryID *string) (Operation, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return Operation{}, err
	}

	defer func() { _ = tx.Rollback(ctx) }()

	q := apidb.New(tx)
	key := apidb.GetOperationParams{UserID: userID, ID: id}
	row, err := q.GetOperation(ctx, key)
	if errors.Is(err, pgx.ErrNoRows) {
		return Operation{}, ErrOperationNotFound
	}

	if err != nil {
		return Operation{}, err
	}

	// Месяц операции неизменяем. Импорт создаёт ledger_periods до записи операций.
	if _, err := q.LockLedgerPeriod(ctx, apidb.LockLedgerPeriodParams{UserID: userID, Month: row.Month}); err != nil {
		return Operation{}, err
	}

	row, err = q.GetOperation(ctx, key)
	if errors.Is(err, pgx.ErrNoRows) {
		return Operation{}, ErrOperationNotFound
	}

	if err != nil {
		return Operation{}, err
	}

	var category pgtype.Text

	if categoryID != nil {
		if err := requireCategory(ctx, q, *categoryID); err != nil {
			return Operation{}, err
		}

		category = pgtype.Text{String: *categoryID, Valid: true}
	}

	if row.CategoryManual && row.CategoryID == category {
		return operationFromRow(row), tx.Commit(ctx)
	}

	previous, err := categoryAudit(row.CategoryID, row.CategoryManual)
	if err != nil {
		return Operation{}, err
	}

	current, err := categoryAudit(category, true)
	if err != nil {
		return Operation{}, err
	}

	row, err = q.SetOperationCategory(ctx, apidb.SetOperationCategoryParams{UserID: userID, ID: id, CategoryID: category})
	if err != nil {
		return Operation{}, err
	}

	if err := q.CreateAuditEntry(ctx, apidb.CreateAuditEntryParams{
		ID: rand.Text(), UserID: userID, ActorID: userID, EntityType: "operation", EntityID: id,
		Action: "operation.category_changed", OldValue: previous, NewValue: current,
	}); err != nil {
		return Operation{}, err
	}

	return operationFromRow(row), tx.Commit(ctx)
}

func (s *Service) ExpensesByCategory(ctx context.Context, userID string, month time.Time) (MonthlyExpenses, error) {
	rows, err := apidb.New(s.db).GetExpensesByCategory(ctx, apidb.GetExpensesByCategoryParams{
		UserID: userID, Month: pgtype.Date{Time: month, Valid: true},
	})
	if err != nil {
		return MonthlyExpenses{}, err
	}

	result := MonthlyExpenses{Month: month.Format("2006-01"), Currency: "RUB", Total: "0", Items: make([]CategoryExpense, 0, len(rows))}
	if len(rows) == 0 {
		return result, nil
	}

	// Группы положительны, поэтому предел для итога покрывает и суммы отдельных групп.
	result.Total = rows[0].Total
	if _, err := strconv.ParseInt(result.Total, 10, 64); err != nil {
		return MonthlyExpenses{}, ErrExpenseOverflow
	}

	for _, row := range rows {
		result.Items = append(result.Items, CategoryExpense{CategoryID: categoryPointer(row.CategoryID), Amount: row.Amount})
	}

	return result, nil
}

func requireCategory(ctx context.Context, q *apidb.Queries, id string) error {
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

func categoryAudit(id pgtype.Text, manual bool) ([]byte, error) {
	return json.Marshal(struct {
		CategoryID *string `json:"categoryId"`
		Manual     bool    `json:"manual"`
	}{categoryPointer(id), manual})
}

func categoryPointer(id pgtype.Text) *string {
	if !id.Valid {
		return nil
	}

	return &id.String
}

func operationFromRow(row apidb.AppOperation) Operation {
	return Operation{
		ID: row.ID, ExternalID: row.ExternalID, OccurredAt: row.OccurredAt.UTC(),
		Month: row.Month.Time.Format("2006-01"), Amount: strconv.FormatInt(row.AmountKopecks, 10),
		Currency: row.Currency, Merchant: row.Merchant, MCC: row.Mcc, ImportID: row.ImportID,
		CreatedAt: row.CreatedAt.UTC(), CategoryID: categoryPointer(row.CategoryID),
	}
}
