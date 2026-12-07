package pgnotifications

import (
	"context"
	"errors"
	"smart_budget/internal/adapters/pushwire"
	"smart_budget/internal/app/notifications"
	"smart_budget/internal/db/notificationsdb"

	domain "smart_budget/internal/domain/push"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	db *pgxpool.Pool
	q  *notificationsdb.Queries
}

func New(db *pgxpool.Pool) *Store {
	return &Store{db: db, q: notificationsdb.New(db)}
}

func (s *Store) UpsertSubscription(ctx context.Context, sub domain.Subscription) (bool, error) {
	n, err := s.q.UpsertSubscription(ctx, notificationsdb.UpsertSubscriptionParams{
		ID: sub.ID, UserID: sub.UserID, SessionID: sub.SessionID, ExpiresAt: sub.ExpiresAt,
		Endpoint: sub.Endpoint, P256dh: sub.P256dh, Auth: sub.Auth,
	})

	return n != 0, err
}

func (s *Store) DeleteUserSubscription(ctx context.Context, sub domain.Subscription) error {
	return s.q.DeleteUserSubscription(ctx, notificationsdb.DeleteUserSubscriptionParams{UserID: sub.UserID, SessionID: sub.SessionID, Endpoint: sub.Endpoint})
}

func (s *Store) Reject(ctx context.Context, pos notifications.Position, reason string) error {
	return s.q.RejectEvent(ctx, notificationsdb.RejectEventParams{Topic: pos.Topic, Partition: pos.Partition, RecordOffset: pos.Offset, Reason: reason})
}

func (s *Store) Accept(ctx context.Context, event domain.Event) error {
	payload, err := push.Encode(event)
	if err != nil {
		return err
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}

	defer func() { _ = tx.Rollback(ctx) }()

	q := s.q.WithTx(tx)
	inserted, err := q.AcceptEvent(ctx, notificationsdb.AcceptEventParams{ID: event.ID, Payload: payload})
	if err != nil {
		return err
	}

	if inserted > 0 {
		if err := q.CreateDeliveryJobs(ctx, notificationsdb.CreateDeliveryJobsParams{EventID: event.ID, UserID: event.UserID}); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (s *Store) Claim(ctx context.Context, token string) (notifications.Job, bool, error) {
	row, err := s.q.ClaimDelivery(ctx, token)
	if errors.Is(err, pgx.ErrNoRows) {
		return notifications.Job{}, false, nil
	}

	return notifications.Job{EventID: row.EventID, SubscriptionID: row.SubscriptionID, Attempts: row.Attempts}, err == nil, err
}

func (s *Store) GetDelivery(ctx context.Context, job notifications.Job) (notifications.Delivery, bool, error) {
	row, err := s.q.GetDelivery(ctx, notificationsdb.GetDeliveryParams{EventID: job.EventID, SubscriptionID: job.SubscriptionID})
	if errors.Is(err, pgx.ErrNoRows) {
		return notifications.Delivery{}, false, nil
	}

	if err != nil {
		return notifications.Delivery{}, false, err
	}

	event, parseErr := push.Decode(row.Payload)

	return notifications.Delivery{
		Event: event, InvalidPayload: parseErr != nil,
		Subscription: domain.Subscription{ID: job.SubscriptionID, UserID: row.UserID, SessionID: row.SessionID, ExpiresAt: row.ExpiresAt, Endpoint: row.Endpoint, P256dh: row.P256dh, Auth: row.Auth},
	}, true, nil
}

func (s *Store) Complete(ctx context.Context, job notifications.Job, token string, finish notifications.Completion) error {
	return s.q.CompleteDelivery(ctx, notificationsdb.CompleteDeliveryParams{
		EventID: job.EventID, SubscriptionID: job.SubscriptionID, LeaseToken: token,
		State: finish.State, LastStatus: int32(finish.Status), LastError: finish.Reason, NextAt: finish.NextAt,
	})
}

func (s *Store) RemoveSubscription(ctx context.Context, id, sessionID string) error {
	return s.q.DeleteSessionSubscription(ctx, notificationsdb.DeleteSessionSubscriptionParams{ID: id, SessionID: sessionID})
}

func (s *Store) Cleanup(ctx context.Context) (removed, pending, failed int64, err error) {
	for _, prune := range []func(context.Context) (int64, error){s.q.PruneSubscriptions, s.q.PruneJobs, s.q.PruneInbox, s.q.PruneRejectedEvents} {
		n, err := prune(ctx)
		if err != nil {
			return removed, 0, 0, err
		}

		removed += n
	}

	status, err := s.q.DeliveryStatus(ctx)

	return removed, status.Pending, status.Failed, err
}
