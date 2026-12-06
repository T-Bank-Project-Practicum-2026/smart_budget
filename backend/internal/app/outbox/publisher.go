package outbox

import (
	"context"
	"log/slog"
	"smart_budget/internal/domain/push"
	"smart_budget/internal/platform/logs"
	"time"
)

const (
	operationTimeout    = 10 * time.Second
	produceTimeout      = 5 * time.Second
	publishInterval     = time.Second
	maintenanceInterval = time.Minute
	batchSize           = 100
	maxRetryExponent    = 8
)

type Pending struct {
	ID             string
	Event          push.Event
	InvalidPayload bool
	Attempts       int32
}

type Status uint8

const (
	Published Status = iota
	Quarantined
	Retry
)

type Result struct {
	Status Status
	NextAt time.Time
}

type Store interface {
	WithPending(context.Context, func(context.Context, Pending) Result) (bool, error)
	Cleanup(context.Context) (removed, pending, quarantined int64, err error)
}

type Producer interface {
	Publish(context.Context, push.Event) error
}

type Publisher struct {
	store    Store
	producer Producer
}

func New(store Store, producer Producer) *Publisher {
	return &Publisher{store: store, producer: producer}
}

func (p *Publisher) PublishOne(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)

	defer cancel()

	var (
		selected Pending
		result   Result
	)

	found, err := p.store.WithPending(ctx, func(ctx context.Context, pending Pending) Result {
		selected = pending
		result = p.publish(ctx, pending)

		return result
	})
	if err != nil || !found {
		return false, err
	}

	switch result.Status {
	case Quarantined:
		slog.Error("outbox event quarantined", "event_id", selected.ID, "reason", "invalid_payload")

	case Retry:
		slog.Warn("outbox publish deferred", "event_id", selected.ID, "attempt", selected.Attempts+1, "reason", "broker_unavailable")

		return false, nil
	}

	return true, nil
}

func (p *Publisher) publish(ctx context.Context, pending Pending) Result {
	if pending.InvalidPayload {
		return Result{Status: Quarantined}
	}

	produceCtx, stopProduce := context.WithTimeout(ctx, produceTimeout)

	defer stopProduce()

	if err := p.producer.Publish(produceCtx, pending.Event); err != nil {
		delay := time.Duration(1<<min(pending.Attempts+1, maxRetryExponent)) * time.Second

		return Result{Status: Retry, NextAt: time.Now().Add(delay)}
	}

	return Result{Status: Published}
}

func (p *Publisher) Run(ctx context.Context) error {
	ticker := time.NewTicker(publishInterval)

	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case <-ticker.C:
			for range batchSize {
				sent, err := p.PublishOne(ctx)
				if err != nil {
					logs.Error("outbox.publish", err)
					break
				}

				if !sent {
					break
				}
			}
		}
	}
}
