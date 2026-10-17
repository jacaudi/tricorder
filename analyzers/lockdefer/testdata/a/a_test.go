package a

import (
	"sync"
	"testing"
)

// Test files are checked.
func TestLocked(t *testing.T) {
	var mu sync.Mutex
	mu.Lock() // want `^mu.Lock is still held at the return on line 14;`
	if testing.Short() {
		t.Log("short")
		return
	}
	mu.Unlock()
}
