package fixture

import (
	"fmt"
	"log/slog"
)

// Load logs fn's error and also returns it; logandreturn wants one or the other.
func Load(logger *slog.Logger, fn func() error) error {
	if err := fn(); err != nil {
		logger.Debug("load", "err", err)
		return fmt.Errorf("load: %w", err)
	}
	return nil
}
