// Package store is under internal/; without the application setting it is
// still library code and is checked.
package store

import (
	"context"
	"log/slog"
)

func Open(ctx context.Context) {
	slog.InfoContext(ctx, "opened") // want `^library code logs at Info via slog\.InfoContext;`
}
