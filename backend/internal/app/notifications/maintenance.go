package notifications

import (
	"context"
	"log/slog"
	"smart_budget/internal/platform/logs"
	"time"
)

func (s *Service) Maintain(ctx context.Context) error {
	ticker := time.NewTicker(maintenanceInterval)

	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case <-ticker.C:
			if err := s.Cleanup(ctx); err != nil {
				logs.Error("notifications.maintenance", err)
			}
		}
	}
}

func (s *Service) Cleanup(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, maintenanceTimeout)

	defer cancel()

	removed, pending, failed, err := s.store.Cleanup(ctx)
	if err != nil {
		return err
	}

	slog.Info("notifications maintenance", "removed", removed, "pending", pending, "failed", failed)

	return nil
}
