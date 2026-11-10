// Package lib is library code in a module checked out under a directory named
// cmd, whose module path has a cmd element too: neither is a cmd directory of
// the module, so the package is checked.
package lib

import (
	"context"
	"log/slog"
)

func Report(ctx context.Context) {
	slog.Log(ctx, slog.LevelWarn, "warned") // want `^library code logs at Warn via slog\.Log;`
}
