package a

import (
	"context"
	"testing"
)

// Test helpers fail through t.

func helper(t *testing.T, ctx context.Context) {
	t.Helper()
	if err := fetch(ctx, "a"); err != nil {
		t.Fatal(err)
	}
}

func tbHelper(tb testing.TB, ctx context.Context) bool {
	tb.Helper()
	return ctx.Err() == nil
}

// _test.go files are checked.
func waitFor(ctx context.Context) bool { // want `^waitFor reads ctx\.Err\(\) but returns no error`
	return ctx.Err() == nil
}

func TestHelper(t *testing.T) {
	helper(t, t.Context())
	_ = tbHelper(t, t.Context())
	_ = waitFor(t.Context())
}
