package finance

import (
	"context"
	"errors"
	"smart_budget/internal/domain/push"
	"time"

	domain "smart_budget/internal/domain/finance"
)

var (
	ErrNotFound = errors.New("financial record not found")
	ErrConflict = errors.New("financial record already exists")
)

type TimezoneReader interface {
	GetUserTimezone(context.Context, string) (string, error)
}

type Transaction interface {
	Commit(context.Context) error
	Rollback(context.Context) error
}

type BudgetSnapshot interface {
	Transaction
	BudgetReader
}

type BudgetTransaction interface {
	BudgetSnapshot
	BudgetWriter
	LedgerWriter
	ThresholdStore
	TimezoneReader
	CategoryExists(context.Context, string) (bool, error)
}

type GoalTransaction interface {
	Transaction
	GoalWriter
	LedgerWriter
}

type ImportTransaction interface {
	Transaction
	ImportWriter
	LedgerWriter
	ThresholdStore
}

type BudgetReader interface {
	GetBudget(ctx context.Context, userID string, month time.Time) (domain.Budget, error)
	ListBudgetLimits(ctx context.Context, userID string, month time.Time) ([]domain.BudgetLimit, error)
	GetExpensesByCategory(ctx context.Context, userID string, month time.Time) ([]domain.Expense, error)
	GetIncomesByCategory(ctx context.Context, userID string, month time.Time) ([]domain.Expense, error)
}

type BudgetWriter interface {
	SaveBudget(context.Context, SaveBudgetParams) error
	DeleteBudgetLimits(ctx context.Context, userID string, month time.Time) error
	InsertBudgetLimit(context.Context, InsertBudgetLimitParams) error
}

type ThresholdStore interface {
	ReachedBudgetThresholds(ctx context.Context, userID string, months []time.Time) ([]domain.BudgetThreshold, error)
	QueueBudgetNotification(context.Context, string, push.Event) error
}

type GoalStore interface {
	GetUserGoals(context.Context, string) ([]domain.Goal, error)
	DeleteGoal(ctx context.Context, userID, id string) error
	TimezoneReader
}

type GoalWriter interface {
	LockGoalOwner(context.Context, string) (string, error)
	CreateGoal(context.Context, CreateGoalParams) (domain.Goal, error)
	CountUserGoals(context.Context, string) (int64, error)
	GetGoal(ctx context.Context, userID, id string) (domain.Goal, error)
	LockGoal(ctx context.Context, userID, id string) (domain.Goal, error)
	GetGoalContribution(ctx context.Context, goalID, requestKey string) (int64, error)
	CreateGoalContribution(context.Context, CreateGoalContributionParams) error
	UpdateGoalProgress(context.Context, UpdateGoalProgressParams) (domain.Goal, error)
	TimezoneReader
}

type ImportReader interface {
	GetImport(ctx context.Context, userID, id string) (domain.Import, error)
	ListImports(context.Context, string) ([]domain.Import, error)
	FindImportIDByIdempotencyKey(ctx context.Context, userID, key string) (string, error)
	CategoryExists(context.Context, string) (bool, error)
	ListCategories(context.Context) ([]domain.Category, error)
	ListOperations(context.Context, ListOperationsParams) ([]domain.OperationListItem, error)
	GetExpensesByCategory(ctx context.Context, userID string, month time.Time) ([]domain.Expense, error)
	GetIncomesByCategory(ctx context.Context, userID string, month time.Time) ([]domain.Expense, error)
	GetOperation(ctx context.Context, userID, id string) (domain.Operation, error)
	ListMCCCategories(ctx context.Context) (map[string]string, error)
}

type ImportWriter interface {
	TimezoneReader
	CreateImport(context.Context, CreateImportParams) error
	GetImport(ctx context.Context, userID, id string) (domain.Import, error)
	CompleteImport(context.Context, CompleteImportParams) error
	FindOperationsByExternalIDs(ctx context.Context, userID string, externalIDs []string) ([]domain.ImportedOperation, error)
	InsertOperations(context.Context, []InsertOperationParams) (int64, error)
	GetOperation(ctx context.Context, userID, id string) (domain.Operation, error)
	InsertManualOperation(context.Context, InsertManualOperationParams) (domain.Operation, error)
	GetOperationByCreateKey(ctx context.Context, userID, key string) (domain.Operation, error)
	UpdateOperation(context.Context, UpdateOperationParams) (domain.Operation, error)
	DeleteOperation(ctx context.Context, userID, id string) error
	CategoryExists(context.Context, string) (bool, error)
	ListMCCCategories(ctx context.Context) (map[string]string, error)
}

type LedgerWriter interface {
	CreateAuditEntry(context.Context, domain.AuditEntry) error
	LockPeriods(ctx context.Context, userID, timezone string, months ...time.Time) error
}

type SaveBudgetParams struct {
	UserID               string
	Month                time.Time
	PlannedIncomeKopecks int64
	Mode                 string
}

type InsertBudgetLimitParams struct {
	UserID       string
	Month        time.Time
	CategoryID   string
	LimitKopecks int64
	ShareBps     *int32
}

type CreateGoalParams struct {
	ID            string
	UserID        string
	Name          string
	TargetKopecks int64
	Deadline      *time.Time
}

type CreateGoalContributionParams struct {
	GoalID        string
	RequestKey    string
	AmountKopecks int64
}

type UpdateGoalProgressParams struct {
	CurrentKopecks int64
	ID             string
	UserID         string
}

type ListOperationsParams struct {
	UserID             string
	Ignored            *bool
	Month              *time.Time
	CategoryFilter     string
	AfterID            string
	SortBy             string
	AfterUncategorized bool
	Ascending          bool
	AfterName          string
	AfterAmount        int64
	AfterTime          time.Time
	PageSize           int32
}

type CreateImportParams struct {
	ID             string
	UserID         string
	IdempotencyKey *string
	FileName       string
	FileHash       string
}

type CompleteImportParams struct {
	TotalRows       int32
	ImportedRows    int32
	SkippedRows     int32
	DuplicateRows   int32
	ConflictRows    int32
	FailedRows      int32
	Errors          []byte
	ErrorsTruncated bool
	ID              string
	UserID          string
}

type InsertOperationParams struct {
	ID               string
	UserID           string
	ImportID         string
	ExternalID       string
	OccurredAt       time.Time
	Month            time.Time
	AmountKopecks    int64
	Currency         string
	Merchant         string
	MCC              string
	CategoryID       *string
	CategoryManual   bool
	RowHash          string
	OriginalMerchant string
}

type InsertManualOperationParams struct {
	ID             string
	UserID         string
	OccurredAt     time.Time
	Month          time.Time
	AmountKopecks  int64
	Merchant       string
	MCC            string
	CategoryID     *string
	CategoryManual bool
	Ignored        bool
	CreateKey      string
	CreateHash     string
}

type UpdateOperationParams struct {
	UserID         string
	ID             string
	OccurredAt     time.Time
	Month          time.Time
	AmountKopecks  int64
	Merchant       string
	MCC            string
	CategoryID     *string
	CategoryManual bool
	Ignored        bool
}
