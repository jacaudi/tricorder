// Package cmdutil is library code: cmdutil/ is not a cmd/ directory.
package cmdutil

import (
	"context"
	"log/slog"
)

func Report(ctx context.Context) {
	slog.Log(ctx, slog.LevelWarn, "warned") // want `^library code logs at Warn via slog\.Log;`
}
