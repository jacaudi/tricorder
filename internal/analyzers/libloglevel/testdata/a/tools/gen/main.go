// Command gen is package main outside cmd/: a binary, so not library code.
package main

import (
	"context"
	"log/slog"
)

func main() {
	slog.Log(context.Background(), slog.LevelInfo, "generated")
	slog.Info("generated")
}
