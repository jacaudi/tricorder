package a

import (
	"errors"
	"fmt"
	"testing"
)

// Test files are checked too.
func TestWrap(t *testing.T) {
	err := fmt.Errorf("failed to set up: %w", errors.New("boom")) // want `^error wrap starts with "failed to"`
	t.Log(err)
}
