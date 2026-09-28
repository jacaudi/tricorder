// Package up051 shows context.Context parameters that are not first.
package up051

import (
	"context"
	"testing"
)

func fetch(id string, ctx context.Context) error { // UP-51: ctx not first parameter
	_ = id
	return ctx.Err()
}

func helper(t *testing.T, ctx context.Context) { // UP-51: test helper puts t before ctx
	t.Helper()
	if err := fetch("a", ctx); err != nil {
		t.Fatal(err)
	}
}

func TestFetch(t *testing.T) {
	helper(t, t.Context())
}
