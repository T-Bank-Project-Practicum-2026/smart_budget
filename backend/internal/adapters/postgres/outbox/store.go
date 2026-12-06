package pgoutbox

import (
	"context"
	"errors"
	"smart_budget/internal/adapters/pushwire"
	"smart_budget/internal/app/outbox"
	"smart_budget/internal/db/outboxdb"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	db *pgxpool.Pool
	q  *outboxdb.Queries
}

func New(db *pgxpool.Pool) *Store {
	return &Store{db: db, q: outboxdb.New(db)}
}

func (s *Store) WithPending(ctx context.Context, consume func(context.Context, outbox.Pending) outbox.Result) (bool, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return false, err
	}

	defer func() { _ = tx.Rollback(ctx) }()

	q := s.q.WithTx(tx)
	row, err := q.LockNextEvent(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	event, decodeErr := push.Decode(row.Payload)
	result := consume(ctx, outbox.Pending{ID: row.ID, Event: event, InvalidPayload: decodeErr != nil, Attempts: row.Attempts})

	switch result.Status {
	case outbox.Published:
		err = q.MarkPublished(ctx, row.ID)

	case outbox.Quarantined:
		err = q.QuarantineEvent(ctx, row.ID)

	case outbox.Retry:
		err = q.RetryEvent(ctx, outboxdb.RetryEventParams{ID: row.ID, NextAt: result.NextAt})
	}

	if err != nil {
		return false, err
	}

	return true, tx.Commit(ctx)
}

func (s *Store) Cleanup(ctx context.Context) (removed, pending, quarantined int64, err error) {
	for _, prune := range []func(context.Context) (int64, error){s.q.PruneSessions, s.q.PruneAuthAttempts, s.q.PrunePublishedEvents} {
		n, err := prune(ctx)
		if err != nil {
			return removed, 0, 0, err
		}

		removed += n
	}

	status, err := s.q.OutboxStatus(ctx)

	return removed, status.Pending, status.Quarantined, err
}
