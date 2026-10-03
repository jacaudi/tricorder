package a

import (
	"errors"
	"testing"
)

var errSentinel = errors.New("sentinel")

// A non-test file is not checked.
func checkAll(t *testing.T, cases []int) {
	for _, c := range cases {
		if c < 0 {
			t.Fatal("negative")
		}
	}
}

type caseT struct{ in, want int }

type myErr struct{}

func (*myErr) Error() string { return "" }

type result struct{ err error }

type recorder struct{}

func (recorder) Fatal(args ...any) {}

func cases() []caseT { return nil }

func double(n int) int { return 2 * n }

func load() error { return nil }

func loadTyped() *myErr { return nil }

func loadResult() result { return result{} }
