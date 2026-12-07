package notifications

import (
	"context"
	"smart_budget/internal/domain/push"
	"time"

	"github.com/google/uuid"
)

const (
	TestCooldown       = 10 * time.Second
	MinRequestKeyBytes = 16
	MaxRequestKeyBytes = 100
)

type QueueTx interface {
	FindTest(ctx context.Context, key string) (id string, err error)
	EnqueueTest(ctx context.Context, key string, event push.Event) error
}

type QueueStore interface {
	WithUser(context.Context, string, func(context.Context, QueueTx, *time.Time) error) error
	List(context.Context, string) ([]push.Event, error)
}

type Queue struct {
	store QueueStore
}

func NewQueue(store QueueStore) *Queue {
	return &Queue{store: store}
}

func (q *Queue) SendTest(ctx context.Context, userID, key string) (string, error) {
	var id string

	err := q.store.WithUser(ctx, userID, func(ctx context.Context, tx QueueTx, last *time.Time) error {
		previous, err := tx.FindTest(ctx, key)
		if err != nil {
			return err
		}

		if previous != "" {
			id = previous

			return nil
		}

		if last != nil && time.Since(*last) < TestCooldown {
			return push.ErrRateLimited
		}

		event := push.Event{
			ID: uuid.NewString(), UserID: userID, Title: "Умный бюджет",
			Body: "Тестовое уведомление. Всё работает!", CreatedAt: time.Now().UTC(),
		}
		id = event.ID

		return tx.EnqueueTest(ctx, key, event)
	})

	return id, err
}

func (q *Queue) List(ctx context.Context, userID string) ([]push.Event, error) {
	return q.store.List(ctx, userID)
}
