// Package cmd is a Cobra-style command package: under cmd/, like forbidigo's
// exclusion, so not library code.
package cmd

import (
	"context"
	"log/slog"
)

func Execute(ctx context.Context) {
	slog.Log(ctx, slog.LevelInfo, "starting")
	slog.Info("starting")
}
