package app

import (
	"context"
	"time"

	"github.com/rs/zerolog"
)

// prunable is the Prunable interface of the driver packages, whose stores need a periodic job
// to remove their expired entries.
type prunable interface {
	ClearExpired(ctx context.Context) error
}

// runCleanup removes the expired entries of target at an interval and returns once ctx is canceled.
// It logs a failed run under name, and the next tick tries again.
func runCleanup(ctx context.Context, logger zerolog.Logger, name string, interval time.Duration, target prunable) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := target.ClearExpired(ctx); err != nil && ctx.Err() == nil {
				logger.Error().Err(err).Str("cleanup", name).Msg("failed to clear expired entries")
			}
		}
	}
}
