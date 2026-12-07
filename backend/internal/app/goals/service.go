package goals

import (
	"context"
	"errors"
	"smart_budget/internal/app/finance"
	domain "smart_budget/internal/domain/finance"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	MaxUserGoals     = 10
	MaxTargetKopecks = domain.MaxTargetKopecks
)

var (
	ErrInvalidGoalName        = errors.New("invalid_goal_name")
	ErrInvalidGoalAmount      = domain.ErrInvalidGoalAmount
	ErrDeadlineInPast         = errors.New("deadline_in_past")
	ErrMaxGoalsReached        = errors.New("max_goals_reached")
	ErrGoalNotFound           = errors.New("goal_not_found")
	ErrInvalidContributionKey = errors.New("invalid_idempotency_key")
	ErrContributionConflict   = errors.New("idempotency_conflict")
	ErrGoalLimitExceeded      = errors.New("goal_limit_exceeded")
)

type CreateInput struct {
	Name          string     `json:"name"`
	TargetKopecks string     `json:"targetKopecks"`
	Deadline      *time.Time `json:"deadline,omitempty" format:"date-time" validate:"optional"`
}

type ProgressInput struct {
	AmountKopecks string `json:"amountKopecks"`
}

type Goal struct {
	ID                        string     `json:"id"`
	Name                      string     `json:"name"`
	TargetKopecks             string     `json:"targetKopecks"`
	CurrentKopecks            string     `json:"currentKopecks"`
	Deadline                  *time.Time `json:"deadline,omitempty" format:"date-time" validate:"optional"`
	RecommendedMonthlyKopecks *string    `json:"recommendedMonthlyKopecks" extensions:"x-nullable"`
	CreatedAt                 time.Time  `json:"createdAt"`
	UpdatedAt                 time.Time  `json:"updatedAt"`
}

type Store interface {
	finance.GoalStore
	BeginGoal(context.Context) (finance.GoalTransaction, error)
}

type Service struct {
	store Store
}

func New(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) Create(ctx context.Context, userID string, input CreateInput) (Goal, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || strings.ContainsRune(name, 0) {
		return Goal{}, ErrInvalidGoalName
	}

	amount, err := domain.ParseGoalAmount(input.TargetKopecks)
	if err != nil {
		return Goal{}, err
	}

	tx, err := s.store.BeginGoal(ctx)
	if err != nil {
		return Goal{}, err
	}

	defer func() { _ = tx.Rollback(ctx) }()

	q := tx
	timezone, err := q.LockGoalOwner(ctx, userID)
	if err != nil {
		return Goal{}, err
	}

	location, err := time.LoadLocation(timezone)
	if err != nil {
		return Goal{}, err
	}

	now := time.Now().In(location)
	if input.Deadline != nil && domain.CalendarDate(input.Deadline.In(location)).Before(domain.CalendarDate(now)) {
		return Goal{}, ErrDeadlineInPast
	}

	count, err := q.CountUserGoals(ctx, userID)
	if err != nil {
		return Goal{}, err
	}

	if count >= MaxUserGoals {
		return Goal{}, ErrMaxGoalsReached
	}

	row, err := q.CreateGoal(ctx, finance.CreateGoalParams{
		ID:            uuid.NewString(),
		UserID:        userID,
		Name:          name,
		TargetKopecks: amount,
		Deadline:      input.Deadline,
	})
	if err != nil {
		return Goal{}, err
	}

	return convertGoal(row, now), tx.Commit(ctx)
}

func (s *Service) List(ctx context.Context, userID string) ([]Goal, error) {
	q := s.store
	_, location, err := goalTimezone(ctx, q, userID)
	if err != nil {
		return nil, err
	}

	rows, err := q.GetUserGoals(ctx, userID)
	if err != nil {
		return nil, err
	}

	now := time.Now().In(location)
	result := make([]Goal, 0, len(rows))

	for _, row := range rows {
		result = append(result, convertGoal(row, now))
	}

	return result, nil
}

func (s *Service) AddProgress(ctx context.Context, userID, goalID, key string, input ProgressInput) (Goal, error) {
	if !domain.ValidIdempotencyKey(key) || !utf8.ValidString(key) || strings.ContainsRune(key, 0) {
		return Goal{}, ErrInvalidContributionKey
	}

	amount, err := domain.ParseGoalAmount(input.AmountKopecks)
	if err != nil {
		return Goal{}, err
	}

	tx, err := s.store.BeginGoal(ctx)
	if err != nil {
		return Goal{}, err
	}

	defer func() { _ = tx.Rollback(ctx) }()

	q := tx
	if _, err := q.GetGoal(ctx, userID, goalID); err != nil {
		return Goal{}, goalLookupError(err)
	}

	timezone, location, err := goalTimezone(ctx, q, userID)
	if err != nil {
		return Goal{}, err
	}

	now := time.Now().In(location)
	if err := tx.LockPeriods(ctx, userID, timezone, domain.MonthStart(now, location)); err != nil {
		return Goal{}, err
	}

	goal, err := q.LockGoal(ctx, userID, goalID)
	if err != nil {
		return Goal{}, goalLookupError(err)
	}

	previous, err := q.GetGoalContribution(ctx, goalID, key)
	if err == nil {
		if previous != amount {
			return Goal{}, ErrContributionConflict
		}

		return convertGoal(goal, now), nil
	}

	if !errors.Is(err, finance.ErrNotFound) {
		return Goal{}, err
	}

	if amount > goal.TargetKopecks-goal.CurrentKopecks {
		return Goal{}, ErrGoalLimitExceeded
	}

	if err := q.CreateGoalContribution(ctx, finance.CreateGoalContributionParams{GoalID: goalID, RequestKey: key, AmountKopecks: amount}); err != nil {
		return Goal{}, err
	}

	row, err := q.UpdateGoalProgress(ctx, finance.UpdateGoalProgressParams{CurrentKopecks: amount, ID: goalID, UserID: userID})
	if err != nil {
		return Goal{}, err
	}

	if err := q.CreateAuditEntry(ctx, domain.AuditEntry{
		ID: uuid.NewString(), UserID: userID, ActorID: userID, EntityType: "goal", EntityID: goalID,
		Action: "goal.contribution_added", OldValue: progressAudit(goal.CurrentKopecks), NewValue: progressAudit(row.CurrentKopecks),
	}); err != nil {
		return Goal{}, err
	}

	return convertGoal(row, now), tx.Commit(ctx)
}

func goalLookupError(err error) error {
	if errors.Is(err, finance.ErrNotFound) {
		return ErrGoalNotFound
	}

	return err
}

func goalTimezone(ctx context.Context, q finance.TimezoneReader, userID string) (string, *time.Location, error) {
	timezone, err := q.GetUserTimezone(ctx, userID)
	if err != nil {
		return "", nil, err
	}

	location, err := time.LoadLocation(timezone)

	return timezone, location, err
}

func progressAudit(amount int64) []byte {
	return []byte(`{"currentKopecks":"` + strconv.FormatInt(amount, 10) + `"}`)
}

func (s *Service) Delete(ctx context.Context, userID, goalID string) error {
	return s.store.DeleteGoal(ctx, userID, goalID)
}

func convertGoal(row domain.Goal, now time.Time) Goal {
	g := Goal{
		ID:             row.ID,
		Name:           row.Name,
		TargetKopecks:  strconv.FormatInt(row.TargetKopecks, 10),
		CurrentKopecks: strconv.FormatInt(row.CurrentKopecks, 10),
		Deadline:       row.Deadline,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	}

	g.RecommendedMonthlyKopecks = domain.RecommendedMonthly(row, now)

	return g
}
