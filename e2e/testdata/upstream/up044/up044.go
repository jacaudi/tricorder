// Package up044 plants an error that is both logged and returned (UP-44).
package up044

import (
	"context"
	"fmt"
	"log/slog"
)

// Run runs fn, logs its error, and returns it too.
func Run(ctx context.Context, logger *slog.Logger, fn func() error) error {
	if err := fn(); err != nil {
		logger.DebugContext(ctx, "run step", "error", err) // UP-44: log the error ...
		return fmt.Errorf("run step: %w", err)             // UP-44: ... and also return it
	}
	return nil
}

// Retry runs fn and logs the attempt, but not the error, before returning it.
func Retry(ctx context.Context, logger *slog.Logger, fn func() error) error {
	if err := fn(); err != nil {
		logger.DebugContext(ctx, "retry step", "attempt", 1)
		return fmt.Errorf("retry step: %w", err) // UP-44 allowed: error not logged (control)
	}
	return nil
}
