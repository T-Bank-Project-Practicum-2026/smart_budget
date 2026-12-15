package pgfinance

import (
	"context"
	"errors"
	"slices"
	"smart_budget/internal/app/finance"
	"smart_budget/internal/db/apidb"
	"smart_budget/internal/domain/push"
	"time"

	pushwire "smart_budget/internal/adapters/pushwire"

	domain "smart_budget/internal/domain/finance"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	queries
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{queries: queries{db: apidb.New(pool)}, pool: pool}
}

type queries struct {
	db *apidb.Queries
}

type transaction struct {
	queries
	tx pgx.Tx
}

func (s *Store) begin(ctx context.Context, options pgx.TxOptions) (*transaction, error) {
	tx, err := s.pool.BeginTx(ctx, options)
	if err != nil {
		return nil, err
	}

	return &transaction{queries: queries{db: apidb.New(tx)}, tx: tx}, nil
}

func (s *Store) BeginBudget(ctx context.Context) (finance.BudgetTransaction, error) {
	return s.begin(ctx, pgx.TxOptions{})
}

func (s *Store) BeginBudgetRead(ctx context.Context) (finance.BudgetSnapshot, error) {
	return s.begin(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
}

func (s *Store) BeginGoal(ctx context.Context) (finance.GoalTransaction, error) {
	return s.begin(ctx, pgx.TxOptions{})
}

func (s *Store) BeginImport(ctx context.Context) (finance.ImportTransaction, error) {
	return s.begin(ctx, pgx.TxOptions{})
}

func (t *transaction) Commit(ctx context.Context) error {
	return t.tx.Commit(ctx)
}

func (t *transaction) Rollback(ctx context.Context) error {
	return t.tx.Rollback(ctx)
}

// LockPeriods serializes financial writes in month order.
func (t *transaction) LockPeriods(ctx context.Context, userID, timezone string, months ...time.Time) error {
	slices.SortFunc(months, time.Time.Compare)

	for _, month := range slices.CompactFunc(months, time.Time.Equal) {
		value := date(month)
		if err := t.db.EnsureLedgerPeriod(ctx, apidb.EnsureLedgerPeriodParams{UserID: userID, Month: value, Timezone: timezone}); err != nil {
			return err
		}

		if _, err := t.db.LockLedgerPeriod(ctx, apidb.LockLedgerPeriodParams{UserID: userID, Month: value}); err != nil {
			return err
		}
	}

	return nil
}

func (q queries) QueueBudgetNotification(ctx context.Context, requestKey string, event push.Event) error {
	_, err := q.db.CreateBudgetNotification(ctx, apidb.CreateBudgetNotificationParams{ID: event.ID, UserID: event.UserID, RequestKey: requestKey, Title: event.Title, Body: event.Body})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}

	if err != nil {
		return err
	}

	payload, err := pushwire.Encode(event)
	if err != nil {
		return err
	}

	return q.db.EnqueueNotification(ctx, apidb.EnqueueNotificationParams{ID: event.ID, Payload: payload})
}

func (q queries) GetBudget(ctx context.Context, userID string, month time.Time) (domain.Budget, error) {
	row, err := q.db.GetBudget(ctx, apidb.GetBudgetParams{UserID: userID, Month: date(month)})

	return domain.Budget{PlannedIncomeKopecks: row.PlannedIncomeKopecks, Mode: row.Mode}, translateNotFound(err)
}

func (q queries) ListBudgetLimits(ctx context.Context, userID string, month time.Time) ([]domain.BudgetLimit, error) {
	source, err := q.db.ListBudgetLimits(ctx, apidb.ListBudgetLimitsParams{UserID: userID, Month: date(month)})
	if err != nil {
		return nil, err
	}

	rows := make([]domain.BudgetLimit, 0, len(source))

	for _, row := range source {
		rows = append(rows, domain.BudgetLimit{CategoryID: row.CategoryID, LimitKopecks: row.LimitKopecks, ShareBps: optional(row.ShareBps.Int32, row.ShareBps.Valid)})
	}

	return rows, nil
}

func (q queries) GetExpensesByCategory(ctx context.Context, userID string, month time.Time) ([]domain.Expense, error) {
	source, err := q.db.GetExpensesByCategory(ctx, apidb.GetExpensesByCategoryParams{UserID: userID, Month: date(month)})
	if err != nil {
		return nil, err
	}

	rows := make([]domain.Expense, 0, len(source))

	for _, row := range source {
		rows = append(rows, domain.Expense{CategoryID: optional(row.CategoryID.String, row.CategoryID.Valid), Amount: row.Amount, Total: row.Total})
	}

	return rows, nil
}

func (q queries) GetIncomesByCategory(ctx context.Context, userID string, month time.Time) ([]domain.Expense, error) {
	source, err := q.db.GetIncomesByCategory(ctx, apidb.GetIncomesByCategoryParams{UserID: userID, Month: date(month)})
	if err != nil {
		return nil, err
	}

	rows := make([]domain.Expense, 0, len(source))

	for _, row := range source {
		rows = append(rows, domain.Expense{CategoryID: optional(row.CategoryID.String, row.CategoryID.Valid), Amount: row.Amount, Total: row.Total})
	}

	return rows, nil
}

func (q queries) SaveBudget(ctx context.Context, arg finance.SaveBudgetParams) error {
	return q.db.SaveBudget(ctx, apidb.SaveBudgetParams{UserID: arg.UserID, Month: date(arg.Month), PlannedIncomeKopecks: arg.PlannedIncomeKopecks, Mode: arg.Mode})
}

func (q queries) DeleteBudgetLimits(ctx context.Context, userID string, month time.Time) error {
	return q.db.DeleteBudgetLimits(ctx, apidb.DeleteBudgetLimitsParams{UserID: userID, Month: date(month)})
}

func (q queries) InsertBudgetLimit(ctx context.Context, arg finance.InsertBudgetLimitParams) error {
	return q.db.InsertBudgetLimit(ctx, apidb.InsertBudgetLimitParams{UserID: arg.UserID, Month: date(arg.Month), CategoryID: arg.CategoryID, LimitKopecks: arg.LimitKopecks, ShareBps: intValue(arg.ShareBps)})
}

func (q queries) ReachedBudgetThresholds(ctx context.Context, userID string, months []time.Time) ([]domain.BudgetThreshold, error) {
	source, err := q.db.ReachedBudgetThresholds(ctx, apidb.ReachedBudgetThresholdsParams{UserID: userID, Months: dates(months)})
	if err != nil {
		return nil, err
	}

	rows := make([]domain.BudgetThreshold, 0, len(source))

	for _, row := range source {
		rows = append(rows, domain.BudgetThreshold{Month: row.Month.Time, CategoryID: row.CategoryID, Name: row.Name, Threshold: row.Threshold})
	}

	return rows, nil
}

func (q queries) GetUserGoals(ctx context.Context, arg string) ([]domain.Goal, error) {
	source, err := q.db.GetUserGoals(ctx, arg)
	if err != nil {
		return nil, err
	}

	rows := make([]domain.Goal, 0, len(source))

	for _, row := range source {
		rows = append(rows, goal(row))
	}

	return rows, nil
}

func (q queries) DeleteGoal(ctx context.Context, userID, id string) error {
	return q.db.DeleteGoal(ctx, apidb.DeleteGoalParams{UserID: userID, ID: id})
}

func (q queries) GetUserTimezone(ctx context.Context, arg string) (string, error) {
	row, err := q.db.GetUserTimezone(ctx, arg)

	return row, translateNotFound(err)
}

func (q queries) LockGoalOwner(ctx context.Context, arg string) (string, error) {
	row, err := q.db.LockGoalOwner(ctx, arg)

	return row, translateNotFound(err)
}

func (q queries) CreateGoal(ctx context.Context, arg finance.CreateGoalParams) (domain.Goal, error) {
	row, err := q.db.CreateGoal(ctx, apidb.CreateGoalParams(arg))

	return goal(row), translateNotFound(err)
}

func (q queries) CountUserGoals(ctx context.Context, arg string) (int64, error) {
	row, err := q.db.CountUserGoals(ctx, arg)

	return row, translateNotFound(err)
}

func (q queries) GetGoal(ctx context.Context, userID, id string) (domain.Goal, error) {
	row, err := q.db.GetGoal(ctx, apidb.GetGoalParams{UserID: userID, ID: id})

	return goal(row), translateNotFound(err)
}

func (q queries) LockGoal(ctx context.Context, userID, id string) (domain.Goal, error) {
	row, err := q.db.LockGoal(ctx, apidb.LockGoalParams{UserID: userID, ID: id})

	return goal(row), translateNotFound(err)
}

func (q queries) GetGoalContribution(ctx context.Context, goalID, requestKey string) (int64, error) {
	row, err := q.db.GetGoalContribution(ctx, apidb.GetGoalContributionParams{GoalID: goalID, RequestKey: pgtype.Text{String: requestKey, Valid: true}})

	return row, translateNotFound(err)
}

func (q queries) CreateGoalContribution(ctx context.Context, arg finance.CreateGoalContributionParams) error {
	return q.db.CreateGoalContribution(ctx, apidb.CreateGoalContributionParams{GoalID: arg.GoalID, RequestKey: pgtype.Text{String: arg.RequestKey, Valid: true}, AmountKopecks: arg.AmountKopecks})
}

func (q queries) UpdateGoalProgress(ctx context.Context, arg finance.UpdateGoalProgressParams) (domain.Goal, error) {
	row, err := q.db.UpdateGoalProgress(ctx, apidb.UpdateGoalProgressParams(arg))

	return goal(row), translateNotFound(err)
}

func (q queries) GetImport(ctx context.Context, userID, id string) (domain.Import, error) {
	row, err := q.db.GetImport(ctx, apidb.GetImportParams{UserID: userID, ID: id})

	return importResult(row), translateNotFound(err)
}

func (q queries) ListImports(ctx context.Context, arg string) ([]domain.Import, error) {
	source, err := q.db.ListImports(ctx, arg)
	if err != nil {
		return nil, err
	}

	rows := make([]domain.Import, 0, len(source))

	for _, row := range source {
		rows = append(rows, importResult(row))
	}

	return rows, nil
}

func (q queries) FindImportIDByIdempotencyKey(ctx context.Context, userID, key string) (string, error) {
	row, err := q.db.FindImportIDByIdempotencyKey(ctx, apidb.FindImportIDByIdempotencyKeyParams{UserID: userID, IdempotencyKey: pgtype.Text{String: key, Valid: true}})

	return row, translateNotFound(err)
}

func (q queries) CategoryExists(ctx context.Context, arg string) (bool, error) {
	row, err := q.db.CategoryExists(ctx, arg)

	return row, translateNotFound(err)
}

func (q queries) ListCategories(ctx context.Context) ([]domain.Category, error) {
	source, err := q.db.ListCategories(ctx)
	if err != nil {
		return nil, err
	}

	rows := make([]domain.Category, 0, len(source))

	for _, row := range source {
		rows = append(rows, domain.Category{ID: row.ID, Name: row.Name, Color: row.Color})
	}

	return rows, nil
}

func (q queries) ListOperations(ctx context.Context, arg finance.ListOperationsParams) ([]domain.OperationListItem, error) {
	source, err := q.db.ListOperations(ctx, apidb.ListOperationsParams{UserID: arg.UserID, Ignored: boolValue(arg.Ignored), Month: optionalDate(arg.Month), CategoryFilter: arg.CategoryFilter, AfterID: arg.AfterID, SortBy: arg.SortBy, AfterUncategorized: arg.AfterUncategorized, Ascending: arg.Ascending, AfterName: arg.AfterName, AfterAmount: arg.AfterAmount, AfterTime: arg.AfterTime, PageSize: arg.PageSize})
	if err != nil {
		return nil, err
	}

	rows := make([]domain.OperationListItem, 0, len(source))

	for _, row := range source {
		rows = append(rows, domain.OperationListItem{Operation: operation(row.AppOperation), CategoryName: row.CategoryName})
	}

	return rows, nil
}

func (q queries) GetOperation(ctx context.Context, userID, id string) (domain.Operation, error) {
	row, err := q.db.GetOperation(ctx, apidb.GetOperationParams{UserID: userID, ID: id})

	return operation(row), translateNotFound(err)
}

func (q queries) CreateImport(ctx context.Context, arg finance.CreateImportParams) error {
	err := q.db.CreateImport(ctx, apidb.CreateImportParams{ID: arg.ID, UserID: arg.UserID, IdempotencyKey: textValue(arg.IdempotencyKey), FileName: arg.FileName, FileHash: arg.FileHash})

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return errors.Join(finance.ErrConflict, err)
	}

	return err
}

func (q queries) CompleteImport(ctx context.Context, arg finance.CompleteImportParams) error {
	return q.db.CompleteImport(ctx, apidb.CompleteImportParams(arg))
}

func (q queries) FindOperationsByExternalIDs(ctx context.Context, userID string, externalIDs []string) ([]domain.ImportedOperation, error) {
	source, err := q.db.FindOperationsByExternalIDs(ctx, apidb.FindOperationsByExternalIDsParams{UserID: userID, ExternalIds: externalIDs})
	if err != nil {
		return nil, err
	}

	rows := make([]domain.ImportedOperation, 0, len(source))

	for _, row := range source {
		rows = append(rows, domain.ImportedOperation{ExternalID: row.ExternalID.String, RowHash: row.RowHash.String, Merchant: row.Merchant})
	}

	return rows, nil
}

func (q queries) InsertOperations(ctx context.Context, operations []finance.InsertOperationParams) (int64, error) {
	rows := make([]apidb.InsertOperationsParams, 0, len(operations))

	for _, arg := range operations {
		rows = append(rows, apidb.InsertOperationsParams{
			ID: arg.ID, UserID: arg.UserID, ImportID: pgtype.Text{String: arg.ImportID, Valid: true},
			ExternalID: pgtype.Text{String: arg.ExternalID, Valid: true}, OccurredAt: arg.OccurredAt, Month: date(arg.Month),
			AmountKopecks: arg.AmountKopecks, Currency: arg.Currency, Merchant: arg.Merchant, Mcc: arg.MCC, CategoryID: textValue(arg.CategoryID), CategoryManual: arg.CategoryManual,
			RowHash: pgtype.Text{String: arg.RowHash, Valid: true}, OriginalMerchant: pgtype.Text{String: arg.OriginalMerchant, Valid: true},
		})
	}

	return q.db.InsertOperations(ctx, rows)
}

func (q queries) InsertManualOperation(ctx context.Context, arg finance.InsertManualOperationParams) (domain.Operation, error) {
	row, err := q.db.InsertManualOperation(ctx, apidb.InsertManualOperationParams{ID: arg.ID, UserID: arg.UserID, OccurredAt: arg.OccurredAt, Month: date(arg.Month), AmountKopecks: arg.AmountKopecks, Merchant: arg.Merchant, Mcc: arg.MCC, CategoryID: textValue(arg.CategoryID), CategoryManual: arg.CategoryManual, Ignored: arg.Ignored, CreateKey: pgtype.Text{String: arg.CreateKey, Valid: true}, CreateHash: pgtype.Text{String: arg.CreateHash, Valid: true}})

	return operation(row), translateNotFound(err)
}

func (q queries) GetOperationByCreateKey(ctx context.Context, userID, key string) (domain.Operation, error) {
	row, err := q.db.GetOperationByCreateKey(ctx, apidb.GetOperationByCreateKeyParams{UserID: userID, CreateKey: pgtype.Text{String: key, Valid: true}})

	return operation(row), translateNotFound(err)
}

func (q queries) UpdateOperation(ctx context.Context, arg finance.UpdateOperationParams) (domain.Operation, error) {
	row, err := q.db.UpdateOperation(ctx, apidb.UpdateOperationParams{UserID: arg.UserID, ID: arg.ID, OccurredAt: arg.OccurredAt, Month: date(arg.Month), AmountKopecks: arg.AmountKopecks, Merchant: arg.Merchant, Mcc: arg.MCC, CategoryID: textValue(arg.CategoryID), CategoryManual: arg.CategoryManual, Ignored: arg.Ignored})

	return operation(row), translateNotFound(err)
}

func (q queries) DeleteOperation(ctx context.Context, userID, id string) error {
	return q.db.DeleteOperation(ctx, apidb.DeleteOperationParams{UserID: userID, ID: id})
}

func (q queries) CreateAuditEntry(ctx context.Context, arg domain.AuditEntry) error {
	return q.db.CreateAuditEntry(ctx, apidb.CreateAuditEntryParams(arg))
}

func translateNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return errors.Join(finance.ErrNotFound, err)
	}

	return err
}

func date(value time.Time) pgtype.Date {
	return pgtype.Date{Time: value, Valid: true}
}

func dates(values []time.Time) []pgtype.Date {
	result := make([]pgtype.Date, len(values))

	for i, value := range values {
		result[i] = date(value)
	}

	return result
}

func optionalDate(value *time.Time) pgtype.Date {
	if value == nil {
		return pgtype.Date{}
	}

	return date(*value)
}

func textValue(value *string) pgtype.Text {
	if value == nil {
		return pgtype.Text{}
	}

	return pgtype.Text{String: *value, Valid: true}
}

func intValue(value *int32) pgtype.Int4 {
	if value == nil {
		return pgtype.Int4{}
	}

	return pgtype.Int4{Int32: *value, Valid: true}
}

func boolValue(value *bool) pgtype.Bool {
	if value == nil {
		return pgtype.Bool{}
	}

	return pgtype.Bool{Bool: *value, Valid: true}
}

func optional[T any](value T, valid bool) *T {
	if !valid {
		return nil
	}

	return &value
}

func goal(row apidb.AppGoal) domain.Goal {
	return domain.Goal{
		ID:             row.ID,
		Name:           row.Name,
		TargetKopecks:  row.TargetKopecks,
		CurrentKopecks: row.CurrentKopecks,
		Deadline:       row.Deadline,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	}
}

func importResult(row apidb.AppImport) domain.Import {
	return domain.Import{
		ID:              row.ID,
		FileName:        row.FileName,
		FileHash:        row.FileHash,
		Status:          row.Status,
		TotalRows:       row.TotalRows,
		ImportedRows:    row.ImportedRows,
		SkippedRows:     row.SkippedRows,
		DuplicateRows:   row.DuplicateRows,
		ConflictRows:    row.ConflictRows,
		FailedRows:      row.FailedRows,
		Errors:          row.Errors,
		ErrorsTruncated: row.ErrorsTruncated,
		CreatedAt:       row.CreatedAt,
		FinishedAt:      row.FinishedAt,
	}
}

func operation(row apidb.AppOperation) domain.Operation {
	return domain.Operation{
		ID:             row.ID,
		UserID:         row.UserID,
		ImportID:       optional(row.ImportID.String, row.ImportID.Valid),
		ExternalID:     optional(row.ExternalID.String, row.ExternalID.Valid),
		OccurredAt:     row.OccurredAt,
		Month:          row.Month.Time,
		AmountKopecks:  row.AmountKopecks,
		Currency:       row.Currency,
		Merchant:       row.Merchant,
		MCC:            row.Mcc,
		CreatedAt:      row.CreatedAt,
		CategoryID:     optional(row.CategoryID.String, row.CategoryID.Valid),
		CategoryManual: row.CategoryManual,
		Source:         row.Source,
		Ignored:        row.Ignored,
		DeletedAt:      row.DeletedAt,
		CreateHash:     optional(row.CreateHash.String, row.CreateHash.Valid),
	}
}

func (q queries) ListMCCCategories(ctx context.Context) (map[string]string, error) {
	rows, err := q.db.ListMCCCategories(ctx)
	if err != nil {
		return nil, err
	}

	result := make(map[string]string, len(rows))

	for _, row := range rows {
		result[row.MccCode] = row.CategoryID
	}

	return result, nil
}
