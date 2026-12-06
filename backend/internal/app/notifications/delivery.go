package notifications

import (
	"context"
	"crypto/rand"
	"log/slog"
	mathrand "math/rand/v2"
	"net/http"
	"smart_budget/internal/domain/push"
	"smart_budget/internal/platform/logs"
	"strconv"
	"time"

	"golang.org/x/sync/errgroup"
)

const (
	initialRetryDelay      = 30 * time.Second
	maxRetryDelay          = time.Hour
	maxRetryExponent       = 7
	retryJitter            = 0.2
	maxRetryAfterSeconds   = int(eventTTL / time.Second)
	deliveryTimeout        = 25 * time.Second
	maxDeliveryAttempts    = 32
	maxPushTTLSeconds      = int(time.Hour / time.Second)
	defaultDeliveryWorkers = 4
	maxDeliveryWorkers     = 16
)

const (
	statePending         = "pending"
	stateFailed          = "failed"
	stateDelivered       = "delivered"
	reasonAttemptLimit   = "attempt_limit"
	reasonExpiredSession = "expired_session"
)

func RetryDelay(attempt int, header string, now time.Time) time.Duration {
	delay := min(maxRetryDelay, initialRetryDelay*time.Duration(1<<min(max(attempt-1, 0), maxRetryExponent)))
	delay += time.Duration(float64(delay) * mathrand.Float64() * retryJitter)
	if seconds, err := strconv.Atoi(header); err == nil && seconds > 0 {
		delay = max(delay, time.Duration(min(seconds, maxRetryAfterSeconds))*time.Second)
	} else if when, err := http.ParseTime(header); err == nil {
		delay = max(delay, min(eventTTL, when.Sub(now)))
	}

	return delay
}

func (s *Service) DeliverOne(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, deliveryTimeout)

	defer cancel()

	token := rand.Text()
	job, found, err := s.store.Claim(ctx, token)
	if err != nil || !found {
		return false, err
	}

	delivery, found, err := s.store.GetDelivery(ctx, job)
	if err != nil || !found {
		return true, err
	}

	sub := delivery.Subscription
	finish := func(state, reason string, status int, retryAfter string) (bool, error) {
		err := s.store.Complete(ctx, job, token, Completion{State: state, Status: status, Reason: reason, NextAt: time.Now().Add(RetryDelay(int(job.Attempts), retryAfter, time.Now()))})
		if err == nil {
			slog.Info("push attempt completed", "event_id", job.EventID, "subscription_id", job.SubscriptionID, "attempt", job.Attempts, "state", state, "reason", reason, "provider_status", status)
		}

		return true, err
	}
	remove := func(reason string) (bool, error) {
		err := s.store.RemoveSubscription(ctx, job.SubscriptionID, sub.SessionID)
		if err == nil {
			slog.Info("push subscription disabled", "subscription_id", job.SubscriptionID, "reason", reason)
		}

		return true, err
	}
	event := delivery.Event
	if delivery.InvalidPayload {
		return finish(stateFailed, "invalid_payload", 0, "")
	}

	if event.UserID != sub.UserID {
		return finish(stateFailed, "owner_mismatch", 0, "")
	}

	if time.Since(event.CreatedAt) >= eventTTL {
		return finish(stateFailed, "expired_event", 0, "")
	}

	if job.Attempts > maxDeliveryAttempts {
		return finish(stateFailed, reasonAttemptLimit, 0, "")
	}

	if !sub.ExpiresAt.After(time.Now()) {
		return remove(reasonExpiredSession)
	}

	if push.ValidateSubscription(sub) != nil {
		return finish(stateFailed, "invalid_subscription", 0, "")
	}

	active, err := s.sessions.CheckSession(ctx, sub.UserID, sub.SessionID)
	if err != nil {
		if job.Attempts >= maxDeliveryAttempts {
			return finish(stateFailed, reasonAttemptLimit, 0, "")
		}

		return finish(statePending, "session_check_unavailable", 0, "")
	}

	if !active {
		return remove("revoked_session")
	}

	ttl := min(maxPushTTLSeconds, int(time.Until(sub.ExpiresAt).Seconds()))
	if ttl <= 0 {
		return remove(reasonExpiredSession)
	}

	status, retryAfter, sendErr := s.sender.Send(ctx, sub, event, ttl)

	switch {
	case status == http.StatusNotFound || status == http.StatusGone:
		return remove("provider_gone")

	case sendErr == nil && status >= http.StatusOK && status < http.StatusMultipleChoices:
		return finish(stateDelivered, "", status, "")

	case sendErr != nil || status == http.StatusTooManyRequests || status >= http.StatusInternalServerError:
		if job.Attempts < maxDeliveryAttempts {
			return finish(statePending, "provider_temporary", status, retryAfter)
		}

		return finish(stateFailed, reasonAttemptLimit, status, "")

	default:
		return finish(stateFailed, "provider_rejected", status, "")
	}
}

func (s *Service) Deliver(ctx context.Context) error {
	group, ctx := errgroup.WithContext(ctx)
	workers := s.deliveryWorkers
	if workers <= 0 {
		workers = defaultDeliveryWorkers
	}

	workers = min(workers, maxDeliveryWorkers)

	for range workers {
		group.Go(func() error { return s.deliverLoop(ctx) })
	}

	return group.Wait()
}

func (s *Service) deliverLoop(ctx context.Context) error {
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		sent, err := s.DeliverOne(ctx)
		if err != nil && ctx.Err() == nil {
			logs.Error("notifications.delivery", err)
		}

		if sent && err == nil {
			continue
		}

		timer := time.NewTimer(time.Second)

		select {
		case <-ctx.Done():
			timer.Stop()

			return ctx.Err()

		case <-timer.C:
		}
	}
}
