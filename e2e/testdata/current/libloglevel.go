package fixture

import (
	"context"
	"log/slog"
)

func retry(ctx context.Context, logger *slog.Logger) {
	logger.Log(ctx, slog.LevelWarn, "retrying")
}
