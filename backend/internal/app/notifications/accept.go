package notifications

import (
	"context"
	"log/slog"
	"smart_budget/internal/domain/push"
	"time"
)

func (s *Service) Accept(ctx context.Context, pos Position, event push.Event, decodeErr error) error {
	reason := ""

	switch {
	case decodeErr != nil:
		reason = "invalid_payload"

	case time.Since(event.CreatedAt) >= eventTTL:
		reason = "expired"

	case event.CreatedAt.After(time.Now().Add(maxClockSkew)):
		reason = "future_event"
	}

	if reason != "" {
		if err := s.store.Reject(ctx, pos, reason); err != nil {
			return err
		}

		slog.Warn("notification event rejected", "topic", pos.Topic, "partition", pos.Partition, "offset", pos.Offset, "reason", reason)

		return nil
	}

	return s.store.Accept(ctx, event)
}
