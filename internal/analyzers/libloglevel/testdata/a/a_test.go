package a

import (
	"context"
	"log/slog"
	"testing"
)

// Tests are not library code (design D173).
func TestLog(t *testing.T) {
	slog.Log(t.Context(), slog.LevelError, "in a test")
	slog.Error("in a test")
	helper(t.Context())
}

func helper(ctx context.Context) { slog.Log(ctx, slog.LevelWarn, "in a test helper") }
