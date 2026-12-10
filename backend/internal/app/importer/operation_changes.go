package importer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"smart_budget/internal/app/budget"
	"smart_budget/internal/app/finance"
	domain "smart_budget/internal/domain/finance"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	operationMoveRetries   = 5
	actionOperationCreated = "operation.created"
	actionOperationUpdated = "operation.updated"
	actionOperationDeleted = "operation.deleted"
	actionCategoryChanged  = "operation.category_changed"
)

var (
	ErrInvalidOperation = domain.ErrInvalidOperation
	ErrCreateConflict   = errors.New("idempotency_conflict")
	errOperationMoved   = errors.New("operation moved while acquiring ledger periods")
)

type CreateOperationInput struct {
	OccurredAt time.Time `json:"occurredAt" format:"date-time"`
	Amount     string    `json:"amount" example:"-12500"`
	Merchant   string    `json:"merchant"`
	MCC        string    `json:"mcc,omitempty" validate:"optional"`
	CategoryID *string   `json:"categoryId,omitempty" validate:"optional" extensions:"x-nullable"`
	Ignored    bool      `json:"ignored,omitempty" validate:"optional"`
}

type OperationPatch struct {
	OccurredAt  *time.Time
	Amount      *string
	Merchant    *string
	MCC         *string
	CategoryID  *string
	SetCategory bool
	Ignored     *bool
}

func (s *Service) GetOperation(ctx context.Context, userID, id string) (Operation, error) {
	row, err := s.store.GetOperation(ctx, userID, id)
	if errors.Is(err, finance.ErrNotFound) || row.DeletedAt != nil {
		return Operation{}, ErrOperationNotFound
	}

	return operationFromRow(row), err
}

func (s *Service) CreateOperation(ctx context.Context, userID, key string, input CreateOperationInput) (Operation, bool, error) {
	if key == "" || !validIdempotencyKey(key) || !utf8.ValidString(key) || strings.ContainsRune(key, 0) {
		return Operation{}, false, ErrInvalidIdempotencyKey
	}

	amount, err := domain.OperationAmount(input.Amount)
	if err != nil {
		return Operation{}, false, err
	}

	input.Amount = strconv.FormatInt(amount, 10)
	input.Merchant = strings.TrimSpace(input.Merchant)
	input.OccurredAt = domain.OperationTime(input.OccurredAt)

	if !domain.ValidMerchant(input.Merchant) || !domain.ValidMCC(input.MCC) || input.OccurredAt.IsZero() {
		return Operation{}, false, ErrInvalidOperation
	}

	payload, err := json.Marshal(input)
	if err != nil {
		return Operation{}, false, ErrInvalidOperation
	}

	hash := sha256.Sum256(payload)
	createHash := hex.EncodeToString(hash[:])

	tx, err := s.store.BeginImport(ctx)
	if err != nil {
		return Operation{}, false, err
	}

	defer func() { _ = tx.Rollback(ctx) }()

	q := tx
	timezone, location, err := operationTimezone(ctx, q, userID)
	if err != nil {
		return Operation{}, false, err
	}

	month, err := domain.OperationMonth(input.OccurredAt, location)
	if err != nil {
		return Operation{}, false, err
	}

	if err := tx.LockPeriods(ctx, userID, timezone, month); err != nil {
		return Operation{}, false, err
	}

	category, err := selectCategory(ctx, q, input.CategoryID)
	if err != nil {
		return Operation{}, false, err
	}

	categoryManual := category != nil
	if category == nil && input.MCC != "" {
		mccCategories, err := q.ListMCCCategories(ctx)
		if err != nil {
			return Operation{}, false, err
		}

		if catID, ok := mccCategories[input.MCC]; ok {
			id := catID
			category = &id
		}
	}

	row, err := q.InsertManualOperation(ctx, finance.InsertManualOperationParams{
		ID: uuid.NewString(), UserID: userID, OccurredAt: input.OccurredAt, Month: month,
		AmountKopecks: amount, Merchant: input.Merchant, MCC: input.MCC, CategoryID: category,
		CategoryManual: categoryManual, Ignored: input.Ignored, CreateKey: key, CreateHash: createHash,
	})
	if errors.Is(err, finance.ErrNotFound) {
		row, err = q.GetOperationByCreateKey(ctx, userID, key)
		if err != nil {
			return Operation{}, false, err
		}

		if row.CreateHash == nil || *row.CreateHash != createHash {
			return Operation{}, false, ErrCreateConflict
		}

		return operationFromRow(row), true, nil
	}

	if err != nil {
		return Operation{}, false, err
	}

	if err := auditOperation(ctx, q, userID, row.ID, actionOperationCreated, nil, operationFromRow(row)); err != nil {
		return Operation{}, false, err
	}

	if err := budget.CheckThresholds(ctx, q, userID, month); err != nil {
		return Operation{}, false, err
	}

	return operationFromRow(row), false, tx.Commit(ctx)
}

func (s *Service) ChangeOperationCategory(ctx context.Context, userID, id string, categoryID *string) (Operation, error) {
	return s.changeOperation(ctx, userID, id, OperationPatch{CategoryID: categoryID, SetCategory: true}, actionCategoryChanged)
}

func (s *Service) UpdateOperation(ctx context.Context, userID, id string, patch OperationPatch) (Operation, error) {
	return s.changeOperation(ctx, userID, id, patch, actionOperationUpdated)
}

func (s *Service) DeleteOperation(ctx context.Context, userID, id string) error {
	_, err := s.changeOperation(ctx, userID, id, OperationPatch{}, actionOperationDeleted)

	return err
}

func (s *Service) changeOperation(ctx context.Context, userID, id string, patch OperationPatch, action string) (Operation, error) {
	for range operationMoveRetries {
		row, err := s.changeOperationOnce(ctx, userID, id, patch, action)
		if !errors.Is(err, errOperationMoved) {
			return row, err
		}
	}

	return Operation{}, errOperationMoved
}

func (s *Service) changeOperationOnce(ctx context.Context, userID, id string, patch OperationPatch, action string) (Operation, error) {
	tx, err := s.store.BeginImport(ctx)
	if err != nil {
		return Operation{}, err
	}

	defer func() { _ = tx.Rollback(ctx) }()

	q := tx
	before, err := q.GetOperation(ctx, userID, id)
	if errors.Is(err, finance.ErrNotFound) {
		return Operation{}, ErrOperationNotFound
	}

	if err != nil {
		return Operation{}, err
	}

	deleting := action == actionOperationDeleted
	if before.DeletedAt != nil {
		if deleting {
			return Operation{}, nil
		}

		return Operation{}, ErrOperationNotFound
	}

	timezone, location, err := operationTimezone(ctx, q, userID)
	if err != nil {
		return Operation{}, err
	}

	targetMonth := before.Month
	if patch.OccurredAt != nil {
		month, err := domain.OperationMonth(domain.OperationTime(*patch.OccurredAt), location)
		if err != nil {
			return Operation{}, err
		}

		targetMonth = month
	}

	if err := tx.LockPeriods(ctx, userID, timezone, before.Month, targetMonth); err != nil {
		return Operation{}, err
	}

	current, err := q.GetOperation(ctx, userID, id)
	if err != nil {
		return Operation{}, err
	}

	if current.DeletedAt != nil {
		if deleting {
			return Operation{}, nil
		}

		return Operation{}, ErrOperationNotFound
	}

	if !current.Month.Equal(before.Month) {
		return Operation{}, errOperationMoved
	}

	var (
		updated  domain.Operation
		newValue any
	)

	if deleting {
		if err := q.DeleteOperation(ctx, userID, id); err != nil {
			return Operation{}, err
		}
	} else {
		updated, err = applyOperationPatch(ctx, q, current, patch, targetMonth)
		if err != nil {
			return Operation{}, err
		}

		if updated == current {
			return operationFromRow(current), nil
		}

		newValue = operationFromRow(updated)
	}

	var oldValue any = operationFromRow(current)

	if action == actionCategoryChanged {
		oldValue = categoryAudit(current.CategoryID, current.CategoryManual)
		newValue = categoryAudit(updated.CategoryID, updated.CategoryManual)
	}

	if err := auditOperation(ctx, q, userID, id, action, oldValue, newValue); err != nil {
		return Operation{}, err
	}

	if err := budget.CheckThresholds(ctx, q, userID, current.Month, targetMonth); err != nil {
		return Operation{}, err
	}

	if deleting {
		return Operation{}, tx.Commit(ctx)
	}

	return operationFromRow(updated), tx.Commit(ctx)
}

func applyOperationPatch(ctx context.Context, q finance.ImportWriter, current domain.Operation, patch OperationPatch, targetMonth time.Time) (domain.Operation, error) {
	change := finance.UpdateOperationParams{
		UserID: current.UserID, ID: current.ID, Month: targetMonth,
		OccurredAt: current.OccurredAt, AmountKopecks: current.AmountKopecks,
		Merchant: current.Merchant, MCC: current.MCC, CategoryID: current.CategoryID,
		CategoryManual: current.CategoryManual, Ignored: current.Ignored,
	}
	if patch.OccurredAt != nil {
		change.OccurredAt = domain.OperationTime(*patch.OccurredAt)
	}

	if patch.Amount != nil {
		amount, err := domain.OperationAmount(*patch.Amount)
		if err != nil {
			return domain.Operation{}, err
		}

		change.AmountKopecks = amount
	}

	if patch.Merchant != nil {
		change.Merchant = strings.TrimSpace(*patch.Merchant)
		if !domain.ValidMerchant(change.Merchant) {
			return domain.Operation{}, ErrInvalidOperation
		}
	}

	if patch.MCC != nil {
		change.MCC = *patch.MCC
		if !domain.ValidMCC(change.MCC) {
			return domain.Operation{}, ErrInvalidOperation
		}
	}

	if patch.SetCategory {
		category, err := selectCategory(ctx, q, patch.CategoryID)
		if err != nil {
			return domain.Operation{}, err
		}

		change.CategoryID = category
		change.CategoryManual = true
	}

	if patch.Ignored != nil {
		change.Ignored = *patch.Ignored
	}

	if change.OccurredAt.Equal(current.OccurredAt) && change.Month.Equal(current.Month) &&
		change.AmountKopecks == current.AmountKopecks && change.Merchant == current.Merchant && change.MCC == current.MCC &&
		sameCategory(change.CategoryID, current.CategoryID) && change.CategoryManual == current.CategoryManual && change.Ignored == current.Ignored {
		return current, nil
	}

	return q.UpdateOperation(ctx, change)
}

func auditOperation(ctx context.Context, q finance.LedgerWriter, userID, id, action string, previous, current any) error {
	oldValue, err := json.Marshal(previous)
	if err != nil {
		return err
	}

	newValue, err := json.Marshal(current)
	if err != nil {
		return err
	}

	return q.CreateAuditEntry(ctx, domain.AuditEntry{
		ID: uuid.NewString(), UserID: userID, ActorID: userID, EntityType: "operation", EntityID: id,
		Action: action, OldValue: oldValue, NewValue: newValue,
	})
}

func selectCategory(ctx context.Context, q categoryChecker, id *string) (*string, error) {
	if id == nil {
		return nil, nil
	}

	if err := requireCategory(ctx, q, *id); err != nil {
		return nil, err
	}

	return id, nil
}

func sameCategory(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}

	return *a == *b
}

func operationTimezone(ctx context.Context, q finance.TimezoneReader, userID string) (string, *time.Location, error) {
	timezone, err := q.GetUserTimezone(ctx, userID)
	if err != nil {
		return "", nil, err
	}

	location, err := time.LoadLocation(timezone)

	return timezone, location, err
}
