package a

import (
	"testing"
	"time"
)

// Test files are checked.
func TestWait(t *testing.T) {
	tries := 2 // want `^tries holds a duration as int`
	if time.Duration(tries)*time.Second == 0 {
		t.Fatal("no wait")
	}
}
