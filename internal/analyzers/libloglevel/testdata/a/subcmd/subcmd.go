// Package subcmd is library code: subcmd/ is not a cmd/ directory.
package subcmd

import (
	"context"
	"log/slog"
)

func Report(ctx context.Context) {
	slog.Log(ctx, slog.LevelError, "failed") // want `^library code logs at Error via slog\.Log;`
}
