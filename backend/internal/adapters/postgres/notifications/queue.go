package pgnotifications

import (
	"context"
	"errors"
	"smart_budget/internal/adapters/pushwire"
	"smart_budget/internal/app/notifications"
	"smart_budget/internal/db/apidb"
	"time"

	domain "smart_budget/internal/domain/push"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type QueueStore struct {
	db *pgxpool.Pool
	q  *apidb.Queries
}

func NewQueue(db *pgxpool.Pool) *QueueStore {
	return &QueueStore{db: db, q: apidb.New(db)}
}

func (s *QueueStore) WithUser(ctx context.Context, userID string, op func(context.Context, notifications.QueueTx, *time.Time) error) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}

	defer func() { _ = tx.Rollback(ctx) }()

	q := s.q.WithTx(tx)
	last, err := q.LockPushUser(ctx, userID)
	if err != nil {
		return err
	}

	if err := op(ctx, queueTx{q: q, userID: userID}, last); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

type queueTx struct {
	q      *apidb.Queries
	userID string
}

func (tx queueTx) FindTest(ctx context.Context, key string) (string, error) {
	id, err := tx.q.FindNotification(ctx, apidb.FindNotificationParams{UserID: tx.userID, RequestKey: key})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}

	return id, err
}

func (tx queueTx) EnqueueTest(ctx context.Context, key string, event domain.Event) error {
	payload, err := push.Encode(event)
	if err != nil {
		return err
	}

	if err := tx.q.CreateNotification(ctx, apidb.CreateNotificationParams{ID: event.ID, UserID: tx.userID, RequestKey: key, Title: event.Title, Body: event.Body}); err != nil {
		return err
	}

	if err := tx.q.EnqueueNotification(ctx, apidb.EnqueueNotificationParams{ID: event.ID, Payload: payload}); err != nil {
		return err
	}

	return tx.q.RecordPushTime(ctx, tx.userID)
}

func (s *QueueStore) List(ctx context.Context, userID string) ([]domain.Event, error) {
	rows, err := s.q.ListNotifications(ctx, userID)
	if err != nil {
		return nil, err
	}

	events := make([]domain.Event, 0, len(rows))

	for _, row := range rows {
		events = append(events, domain.Event{ID: row.ID, Title: row.Title, Body: row.Body, CreatedAt: row.CreatedAt})
	}

	return events, nil
}
