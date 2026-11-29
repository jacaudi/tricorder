// Package serve sits in the module's cmd/ directory, so it is not library
// code.
package serve

import (
	"context"
	"log/slog"
)

func Run(ctx context.Context) {
	slog.Log(ctx, slog.LevelInfo, "serving")
	slog.Info("serving")
}
