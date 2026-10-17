package a

import (
	"context"
	"log/slog"

	"a/ext"
)

var _ ext.Runner = runner{}

// runner's Run has the signature ext.Runner fixes, so it cannot return the
// error.
type runner struct{}

func (runner) Run(ctx context.Context) {
	_ = fetch(ctx, "a")
}

// Stop is not part of ext.Runner.
func (runner) Stop(ctx context.Context) { // want `^Stop takes a context and calls fetch, which can fail, but returns no error`
	_ = fetch(ctx, "a")
}

// handler's Enabled has the signature slog.Handler fixes.
type handler struct{ slog.Handler }

func (h handler) Enabled(ctx context.Context, l slog.Level) bool {
	return ctx.Err() == nil && h.Handler.Enabled(ctx, l)
}
