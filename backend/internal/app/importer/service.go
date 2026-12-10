package importer

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"smart_budget/internal/app/budget"
	"smart_budget/internal/app/finance"
	domain "smart_budget/internal/domain/finance"
	"smart_budget/internal/domain/statement"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	MaxUploadBytes          int64 = 10 << 20
	sourceIdentifiersPerRow       = 2
)

var (
	ErrFileTooLarge          = errors.New("file_too_large")
	ErrInvalidIdempotencyKey = errors.New("invalid_idempotency_key")
	ErrImportNotFound        = errors.New("import_not_found")
	ErrImportInProgress      = errors.New("import_in_progress")
)

type Input struct {
	Data           []byte
	FileName       string
	IdempotencyKey string
}

type Import struct {
	ID              string               `json:"id"`
	FileName        string               `json:"fileName"`
	FileHash        string               `json:"fileHash"`
	Status          string               `json:"status" enums:"processing,completed,failed"`
	TotalRows       int                  `json:"totalRows"`
	ImportedRows    int                  `json:"importedRows"`
	SkippedRows     int                  `json:"skippedRows"`
	DuplicateRows   int                  `json:"duplicateRows"`
	ConflictRows    int                  `json:"conflictRows"`
	FailedRows      int                  `json:"failedRows"`
	Errors          []statement.RowError `json:"errors"`
	ErrorsTruncated bool                 `json:"errorsTruncated"`
	CreatedAt       time.Time            `json:"createdAt" format:"date-time"`
	FinishedAt      *time.Time           `json:"finishedAt,omitempty" format:"date-time" validate:"optional"`
}

type Operation struct {
	CategoryID *string   `json:"categoryId" extensions:"x-nullable" example:"groceries"`
	ID         string    `json:"id"`
	ExternalID *string   `json:"externalId" extensions:"x-nullable"`
	OccurredAt time.Time `json:"occurredAt" format:"date-time"`
	Month      string    `json:"month" example:"2025-08"`
	Amount     string    `json:"amount" description:"Сумма в копейках"`
	Currency   string    `json:"currency"`
	Merchant   string    `json:"merchant"`
	MCC        string    `json:"mcc"`
	ImportID   *string   `json:"importId" extensions:"x-nullable"`
	Source     string    `json:"source" enums:"manual,tbank_csv"`
	Ignored    bool      `json:"ignored"`
	CreatedAt  time.Time `json:"createdAt" format:"date-time"`
}

type Store interface {
	finance.ImportReader
	BeginImport(context.Context) (finance.ImportTransaction, error)
}

type Service struct {
	store          Store
	parseCSV       func(io.Reader) (statement.Result, error)
	maxUploadBytes int64
}

func New(store Store, parseCSV func(io.Reader) (statement.Result, error)) *Service {
	return &Service{store: store, parseCSV: parseCSV, maxUploadBytes: MaxUploadBytes}
}

func (s *Service) Import(ctx context.Context, userID string, input Input) (Import, bool, error) {
	if !validIdempotencyKey(input.IdempotencyKey) {
		return Import{}, false, ErrInvalidIdempotencyKey
	}

	var idempotencyKey *string

	if input.IdempotencyKey != "" {
		idempotencyKey = &input.IdempotencyKey
		imported, found, err := s.replay(ctx, userID, input.IdempotencyKey)
		if err != nil || found {
			return imported, found, err
		}
	}

	if int64(len(input.Data)) > s.maxUploadBytes {
		return Import{}, false, ErrFileTooLarge
	}

	fileName := strings.TrimSpace(input.FileName)
	if fileName == "" {
		fileName = "operations.csv"
	}

	fileHash := sha256.Sum256(input.Data)
	parsed, err := s.parseCSV(bytes.NewReader(input.Data))
	if err != nil {
		return Import{}, false, err
	}

	tx, err := s.store.BeginImport(ctx)
	if err != nil {
		return Import{}, false, err
	}

	defer func() { _ = tx.Rollback(ctx) }()

	q := tx
	importID := uuid.NewString()
	if err := q.CreateImport(ctx, finance.CreateImportParams{
		ID:             importID,
		UserID:         userID,
		IdempotencyKey: idempotencyKey,
		FileName:       fileName,
		FileHash:       hex.EncodeToString(fileHash[:]),
	}); err != nil {
		if input.IdempotencyKey != "" && errors.Is(err, finance.ErrConflict) {
			_ = tx.Rollback(ctx)

			imported, found, replayErr := s.replay(ctx, userID, input.IdempotencyKey)
			if replayErr != nil || found {
				return imported, found, replayErr
			}
		}

		return Import{}, false, err
	}

	timezone, err := q.GetUserTimezone(ctx, userID)
	if err != nil {
		return Import{}, false, err
	}

	location, err := time.LoadLocation(timezone)
	if err != nil {
		return Import{}, false, fmt.Errorf("invalid user timezone: %w", err)
	}

	candidates := make([]candidate, 0, len(parsed.Rows))

	for _, row := range parsed.Rows {
		candidates = append(candidates, candidate{row: row, month: domain.MonthStart(row.OccurredAt, location)})
	}

	var duplicates, conflicts int

	collected := newErrorCollector(parsed.Errors, parsed.ErrorsTruncated)

	if err := tx.LockPeriods(ctx, userID, timezone, candidateMonths(candidates)...); err != nil {
		return Import{}, false, err
	}

	existing := make(map[string]domain.ImportedOperation, len(candidates))
	if len(candidates) > 0 {
		externalIDs := make([]string, 0, sourceIdentifiersPerRow*len(candidates))

		for _, candidate := range candidates {
			externalIDs = append(externalIDs, candidate.row.ExternalID, candidate.row.LegacyExternalID)
		}

		rows, err := q.FindOperationsByExternalIDs(ctx, userID, externalIDs)
		if err != nil {
			return Import{}, false, err
		}

		for _, row := range rows {
			existing[row.ExternalID] = row
		}
	}

	mccCategories, err := q.ListMCCCategories(ctx)
	if err != nil {
		return Import{}, false, err
	}

	operations := make([]finance.InsertOperationParams, 0, len(candidates))
	changedMonths := make(map[time.Time]bool)

	for _, candidate := range candidates {
		previous, found := existing[candidate.row.ExternalID]
		if !found {
			previous, found = existing[candidate.row.LegacyExternalID]
			found = found && previous.Merchant == candidate.row.Merchant
		}

		if found {
			if previous.RowHash == candidate.row.RowHash {
				duplicates++
			} else {
				conflicts++

				collected.add(candidate.row.Line, "операция с тем же external_id уже существует с другими данными")
			}

			continue
		}

		var categoryID *string

		if catID, ok := mccCategories[candidate.row.MCC]; ok {
			id := catID
			categoryID = &id
		}

		operations = append(operations, finance.InsertOperationParams{
			ID:               uuid.NewString(),
			UserID:           userID,
			ImportID:         importID,
			ExternalID:       candidate.row.ExternalID,
			OccurredAt:       candidate.row.OccurredAt,
			Month:            candidate.month,
			AmountKopecks:    candidate.row.AmountKopecks,
			Currency:         candidate.row.Currency,
			Merchant:         candidate.row.Merchant,
			MCC:              candidate.row.MCC,
			CategoryID:       categoryID,
			CategoryManual:   false,
			RowHash:          candidate.row.RowHash,
			OriginalMerchant: candidate.row.Merchant,
		})

		existing[candidate.row.ExternalID] = domain.ImportedOperation{
			RowHash: candidate.row.RowHash, Merchant: candidate.row.Merchant,
		}
		changedMonths[candidate.month] = true
	}

	var importedRows int64

	if len(operations) > 0 {
		importedRows, err = q.InsertOperations(ctx, operations)
		if err != nil {
			return Import{}, false, err
		}
	}

	errorsJSON, err := json.Marshal(collected.errors)
	if err != nil {
		return Import{}, false, err
	}

	if err := q.CompleteImport(ctx, finance.CompleteImportParams{
		TotalRows:       int32(parsed.TotalRows),
		ImportedRows:    int32(importedRows),
		SkippedRows:     int32(parsed.SkippedRows),
		DuplicateRows:   int32(duplicates),
		ConflictRows:    int32(conflicts),
		FailedRows:      int32(parsed.FailedRows),
		Errors:          errorsJSON,
		ErrorsTruncated: collected.truncated,
		ID:              importID,
		UserID:          userID,
	}); err != nil {
		return Import{}, false, err
	}

	audit, err := json.Marshal(map[string]any{
		"fileName":        fileName,
		"fileHash":        hex.EncodeToString(fileHash[:]),
		"totalRows":       parsed.TotalRows,
		"importedRows":    importedRows,
		"skippedRows":     parsed.SkippedRows,
		"duplicateRows":   duplicates,
		"conflictRows":    conflicts,
		"failedRows":      parsed.FailedRows,
		"errorsTruncated": collected.truncated,
	})
	if err != nil {
		return Import{}, false, err
	}

	if err := q.CreateAuditEntry(ctx, domain.AuditEntry{
		ID:         uuid.NewString(),
		UserID:     userID,
		ActorID:    userID,
		EntityType: "import",
		EntityID:   importID,
		Action:     "import.completed",
		NewValue:   audit,
	}); err != nil {
		return Import{}, false, err
	}

	months := make([]time.Time, 0, len(changedMonths))

	for month := range changedMonths {
		months = append(months, month)
	}

	if err := budget.CheckThresholds(ctx, q, userID, months...); err != nil {
		return Import{}, false, err
	}

	row, err := q.GetImport(ctx, userID, importID)
	if err != nil {
		return Import{}, false, err
	}

	imported, err := convertImport(row)
	if err != nil {
		return Import{}, false, err
	}

	if err := tx.Commit(ctx); err != nil {
		return Import{}, false, err
	}

	return imported, false, nil
}

func (s *Service) GetImport(ctx context.Context, userID, id string) (Import, error) {
	row, err := s.store.GetImport(ctx, userID, id)
	if errors.Is(err, finance.ErrNotFound) {
		return Import{}, ErrImportNotFound
	}

	if err != nil {
		return Import{}, err
	}

	return convertImport(row)
}

func (s *Service) ListImports(ctx context.Context, userID string) ([]Import, error) {
	rows, err := s.store.ListImports(ctx, userID)
	if err != nil {
		return nil, err
	}

	imports := make([]Import, 0, len(rows))

	for _, row := range rows {
		imported, err := convertImport(row)
		if err != nil {
			return nil, err
		}

		imports = append(imports, imported)
	}

	return imports, nil
}

func (s *Service) replay(ctx context.Context, userID, key string) (Import, bool, error) {
	id, err := s.store.FindImportIDByIdempotencyKey(ctx, userID, key)
	if errors.Is(err, finance.ErrNotFound) {
		return Import{}, false, nil
	}

	if err != nil {
		return Import{}, false, err
	}

	imported, err := s.GetImport(ctx, userID, id)
	if err != nil {
		return Import{}, false, err
	}

	if imported.Status == "processing" {
		return Import{}, true, ErrImportInProgress
	}

	return imported, true, nil
}

type candidate struct {
	row   statement.Row
	month time.Time
}

func candidateMonths(candidates []candidate) []time.Time {
	unique := make(map[time.Time]struct{}, len(candidates))

	for _, candidate := range candidates {
		unique[candidate.month] = struct{}{}
	}

	months := make([]time.Time, 0, len(unique))

	for month := range unique {
		months = append(months, month)
	}

	return months
}

type errorCollector struct {
	errors    []statement.RowError
	truncated bool
}

func newErrorCollector(initial []statement.RowError, truncated bool) *errorCollector {
	collected := make([]statement.RowError, 0, len(initial))
	collected = append(collected, initial...)

	return &errorCollector{errors: collected, truncated: truncated}
}

func (c *errorCollector) add(line int, message string) {
	if len(c.errors) >= statement.MaxRowErrors {
		c.truncated = true

		return
	}

	c.errors = append(c.errors, statement.RowError{Line: line, Message: message})
}

func convertImport(row domain.Import) (Import, error) {
	rowErrors := make([]statement.RowError, 0)
	if len(row.Errors) > 0 {
		if err := json.Unmarshal(row.Errors, &rowErrors); err != nil {
			return Import{}, fmt.Errorf("decode import errors: %w", err)
		}
	}

	finishedAt := row.FinishedAt
	if finishedAt != nil {
		value := finishedAt.UTC()
		finishedAt = &value
	}

	return Import{
		ID:              row.ID,
		FileName:        row.FileName,
		FileHash:        row.FileHash,
		Status:          row.Status,
		TotalRows:       int(row.TotalRows),
		ImportedRows:    int(row.ImportedRows),
		SkippedRows:     int(row.SkippedRows),
		DuplicateRows:   int(row.DuplicateRows),
		ConflictRows:    int(row.ConflictRows),
		FailedRows:      int(row.FailedRows),
		Errors:          rowErrors,
		ErrorsTruncated: row.ErrorsTruncated,
		CreatedAt:       row.CreatedAt.UTC(),
		FinishedAt:      finishedAt,
	}, nil
}

func validIdempotencyKey(key string) bool {
	return key == "" || domain.ValidIdempotencyKey(key)
}
