package finance

import "time"

type Category struct {
	ID    string
	Name  string
	Color string
}

type Goal struct {
	ID             string
	Name           string
	TargetKopecks  int64
	CurrentKopecks int64
	Deadline       *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type Import struct {
	ID              string
	FileName        string
	FileHash        string
	Status          string
	TotalRows       int32
	ImportedRows    int32
	SkippedRows     int32
	DuplicateRows   int32
	ConflictRows    int32
	FailedRows      int32
	Errors          []byte
	ErrorsTruncated bool
	CreatedAt       time.Time
	FinishedAt      *time.Time
}

type Operation struct {
	ID             string
	UserID         string
	ImportID       *string
	ExternalID     *string
	OccurredAt     time.Time
	Month          time.Time
	AmountKopecks  int64
	Currency       string
	Merchant       string
	MCC            string
	CreatedAt      time.Time
	CategoryID     *string
	CategoryManual bool
	Source         string
	Ignored        bool
	DeletedAt      *time.Time
	CreateHash     *string
}

type Budget struct {
	PlannedIncomeKopecks int64
	Mode                 string
}

type BudgetLimit struct {
	CategoryID   string
	LimitKopecks int64
	ShareBps     *int32
}

type Expense struct {
	CategoryID *string
	Amount     string
	Total      string
}

type BudgetThreshold struct {
	Month      time.Time
	CategoryID string
	Name       string
	Threshold  int32
}

type ImportedOperation struct {
	ExternalID string
	RowHash    string
	Merchant   string
}

type OperationListItem struct {
	Operation    Operation
	CategoryName string
}

type AuditEntry struct {
	ID         string
	UserID     string
	ActorID    string
	EntityType string
	EntityID   string
	Action     string
	OldValue   []byte
	NewValue   []byte
}
