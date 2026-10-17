package a

import (
	"log/slog"
	"testing"
)

// Test files are checked.
func helper(fn func() error) error {
	err := fn()
	slog.Error("setup", "err", err) // want `err is logged here and returned on line 12;`
	return err
}

// testing methods are not loggers.
func logged(t *testing.T, fn func() error) error {
	err := fn()
	t.Log(err)
	return err
}

func TestHelper(t *testing.T) {
	if err := logged(t, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	_ = helper(func() error { return nil })
}
