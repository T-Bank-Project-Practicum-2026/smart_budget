package outbox

import (
	"context"
	"log/slog"
	"smart_budget/internal/platform/logs"
	"time"
)

func (p *Publisher) Maintain(ctx context.Context) error {
	ticker := time.NewTicker(maintenanceInterval)

	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case <-ticker.C:
			if err := p.Cleanup(ctx); err != nil {
				logs.Error("outbox.maintenance", err)
			}
		}
	}
}

func (p *Publisher) Cleanup(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)

	defer cancel()

	removed, pending, quarantined, err := p.store.Cleanup(ctx)
	if err != nil {
		return err
	}

	slog.Info("outbox maintenance", "removed", removed, "pending", pending, "quarantined", quarantined)

	return nil
}
