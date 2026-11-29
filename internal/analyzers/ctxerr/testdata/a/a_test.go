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

// The exemption is for parameters: a suite method holding t in its receiver
// is reported (plan ruling 28).
type suite struct{ t *testing.T }

func (s *suite) check(ctx context.Context) { // want `^check takes a context and calls fetch, which can fail, but returns no error`
	if err := fetch(ctx, "a"); err != nil {
		s.t.Fatal(err)
	}
}

// _test.go files are checked.
func waitFor(ctx context.Context) bool { // want `^waitFor reads ctx\.Err\(\) but returns no error`
	return ctx.Err() == nil
}

func TestHelper(t *testing.T) {
	helper(t, t.Context())
	_ = tbHelper(t, t.Context())
	_ = waitFor(t.Context())
	go testStarted(t.Context(), &store{})
}
