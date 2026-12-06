package statement

import (
	"errors"
	"time"
)

var (
	ErrEmptyFile     = errors.New("empty csv file")
	ErrInvalidHeader = errors.New("invalid csv header")
	ErrInvalidCSV    = errors.New("invalid csv")
)

const MaxRowErrors = 100

// Row — нормализованная операция-расход из выписки.
type Row struct {
	Line             int
	AccountName      string
	CardMask         string
	OccurredAt       time.Time
	AmountKopecks    int64
	Currency         string
	Merchant         string
	MCC              string
	SourceCategory   string
	LegacyExternalID string
	ExternalID       string
	RowHash          string
}

type RowError struct {
	Line    int    `json:"line"`
	Message string `json:"message"`
}

type Result struct {
	TotalRows       int
	Rows            []Row
	SkippedRows     int
	FailedRows      int
	Errors          []RowError
	ErrorsTruncated bool
}
