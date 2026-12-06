package notifications

import (
	"context"
	"smart_budget/internal/domain/push"
	"time"
)

const (
	eventTTL            = 24 * time.Hour
	maxClockSkew        = 5 * time.Minute
	maintenanceInterval = time.Minute
	maintenanceTimeout  = 10 * time.Second
)

type Position struct {
	Topic     string
	Partition int32
	Offset    int64
}

type Job struct {
	EventID        string
	SubscriptionID string
	Attempts       int32
}

type Delivery struct {
	Subscription   push.Subscription
	Event          push.Event
	InvalidPayload bool
}

type Completion struct {
	State  string
	Status int
	Reason string
	NextAt time.Time
}

type Store interface {
	UpsertSubscription(context.Context, push.Subscription) (bool, error)
	DeleteUserSubscription(context.Context, push.Subscription) error
	Reject(context.Context, Position, string) error
	Accept(context.Context, push.Event) error
	Claim(context.Context, string) (Job, bool, error)
	GetDelivery(context.Context, Job) (Delivery, bool, error)
	Complete(context.Context, Job, string, Completion) error
	RemoveSubscription(context.Context, string, string) error
	Cleanup(context.Context) (removed, pending, failed int64, err error)
}

type SessionChecker interface {
	CheckSession(context.Context, string, string) (bool, error)
}

type PushSender interface {
	Send(context.Context, push.Subscription, push.Event, int) (status int, retryAfter string, err error)
}

type Service struct {
	store           Store
	sessions        SessionChecker
	sender          PushSender
	deliveryWorkers int
}

func New(store Store, sessions SessionChecker, sender PushSender, workers int) *Service {
	return &Service{store: store, sessions: sessions, sender: sender, deliveryWorkers: workers}
}

func (s *Service) Upsert(ctx context.Context, sub push.Subscription) error {
	ok, err := s.store.UpsertSubscription(ctx, sub)
	if err != nil {
		return err
	}

	if !ok {
		return push.ErrSubscriptionConflict
	}

	return nil
}

func (s *Service) Delete(ctx context.Context, sub push.Subscription) error {
	return s.store.DeleteUserSubscription(ctx, sub)
}
