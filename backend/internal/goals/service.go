package goals

import (
	"context"
	"crypto/rand"
	"errors"
	"smart_budget/internal/db/apidb"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	MaxUserGoals     = 10
	MaxTargetKopecks = 100_000_000
)

var (
	ErrInvalidGoalName        = errors.New("invalid_goal_name")
	ErrInvalidGoalAmount      = errors.New("invalid_goal_amount")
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

type Service struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

func (s *Service) Create(ctx context.Context, userID string, input CreateInput) (Goal, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || strings.ContainsRune(name, 0) {
		return Goal{}, ErrInvalidGoalName
	}

	amount, err := parseAmount(input.TargetKopecks)
	if err != nil {
		return Goal{}, err
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return Goal{}, err
	}

	defer func() { _ = tx.Rollback(ctx) }()

	q := apidb.New(tx)
	timezone, err := q.LockGoalOwner(ctx, userID)
	if err != nil {
		return Goal{}, err
	}

	location, err := time.LoadLocation(timezone)
	if err != nil {
		return Goal{}, err
	}

	now := time.Now().In(location)
	if input.Deadline != nil && calendarDate(input.Deadline.In(location)).Before(calendarDate(now)) {
		return Goal{}, ErrDeadlineInPast
	}

	count, err := q.CountUserGoals(ctx, userID)
	if err != nil {
		return Goal{}, err
	}

	if count >= MaxUserGoals {
		return Goal{}, ErrMaxGoalsReached
	}

	row, err := q.CreateGoal(ctx, apidb.CreateGoalParams{
		ID:            rand.Text(),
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
	q := apidb.New(s.db)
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
	if len(key) < 16 || len(key) > 100 || !utf8.ValidString(key) || strings.ContainsRune(key, 0) {
		return Goal{}, ErrInvalidContributionKey
	}

	amount, err := parseAmount(input.AmountKopecks)
	if err != nil {
		return Goal{}, err
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return Goal{}, err
	}

	defer func() { _ = tx.Rollback(ctx) }()

	q := apidb.New(tx)
	if _, err := q.GetGoal(ctx, apidb.GetGoalParams{ID: goalID, UserID: userID}); err != nil {
		return Goal{}, goalLookupError(err)
	}

	timezone, location, err := goalTimezone(ctx, q, userID)
	if err != nil {
		return Goal{}, err
	}

	now := time.Now().In(location)
	month := pgtype.Date{Time: time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC), Valid: true}
	if err := q.EnsureLedgerPeriod(ctx, apidb.EnsureLedgerPeriodParams{UserID: userID, Month: month, Timezone: timezone}); err != nil {
		return Goal{}, err
	}

	if _, err := q.LockLedgerPeriod(ctx, apidb.LockLedgerPeriodParams{UserID: userID, Month: month}); err != nil {
		return Goal{}, err
	}

	goal, err := q.LockGoal(ctx, apidb.LockGoalParams{ID: goalID, UserID: userID})
	if err != nil {
		return Goal{}, goalLookupError(err)
	}

	requestKey := pgtype.Text{String: key, Valid: true}
	previous, err := q.GetGoalContribution(ctx, apidb.GetGoalContributionParams{GoalID: goalID, RequestKey: requestKey})
	if err == nil {
		if previous != amount {
			return Goal{}, ErrContributionConflict
		}

		return convertGoal(goal, now), nil
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return Goal{}, err
	}

	if amount > goal.TargetKopecks-goal.CurrentKopecks {
		return Goal{}, ErrGoalLimitExceeded
	}

	if err := q.CreateGoalContribution(ctx, apidb.CreateGoalContributionParams{GoalID: goalID, RequestKey: requestKey, AmountKopecks: amount}); err != nil {
		return Goal{}, err
	}

	row, err := q.UpdateGoalProgress(ctx, apidb.UpdateGoalProgressParams{CurrentKopecks: amount, ID: goalID, UserID: userID})
	if err != nil {
		return Goal{}, err
	}

	if err := q.CreateAuditEntry(ctx, apidb.CreateAuditEntryParams{
		ID: rand.Text(), UserID: userID, ActorID: userID, EntityType: "goal", EntityID: goalID,
		Action: "goal.contribution_added", OldValue: progressAudit(goal.CurrentKopecks), NewValue: progressAudit(row.CurrentKopecks),
	}); err != nil {
		return Goal{}, err
	}

	return convertGoal(row, now), tx.Commit(ctx)
}

func goalLookupError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrGoalNotFound
	}

	return err
}

func parseAmount(value string) (int64, error) {
	amount, err := strconv.ParseUint(value, 10, 64)
	if err != nil || amount == 0 || amount > MaxTargetKopecks {
		return 0, ErrInvalidGoalAmount
	}

	return int64(amount), nil
}

func goalTimezone(ctx context.Context, q *apidb.Queries, userID string) (string, *time.Location, error) {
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
	return apidb.New(s.db).DeleteGoal(ctx, apidb.DeleteGoalParams{
		ID:     goalID,
		UserID: userID,
	})
}

func calendarDate(value time.Time) time.Time {
	y, m, d := value.Date()

	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func convertGoal(row apidb.AppGoal, now time.Time) Goal {
	g := Goal{
		ID:             row.ID,
		Name:           row.Name,
		TargetKopecks:  strconv.FormatInt(row.TargetKopecks, 10),
		CurrentKopecks: strconv.FormatInt(row.CurrentKopecks, 10),
		Deadline:       row.Deadline,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	}

	remaining := row.TargetKopecks - row.CurrentKopecks
	if remaining == 0 {
		g.RecommendedMonthlyKopecks = new("0")
	} else if row.Deadline != nil {
		deadline := row.Deadline.In(now.Location())
		if !calendarDate(deadline).Before(calendarDate(now)) {
			months := int64((deadline.Year()-now.Year())*12 + int(deadline.Month()-now.Month()) + 1)
			g.RecommendedMonthlyKopecks = new(strconv.FormatInt((remaining+months-1)/months, 10))
		}
	}

	return g
}
