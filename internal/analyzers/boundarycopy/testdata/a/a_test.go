package a

import (
	"sync"
	"testing"
)

// Test files are checked.
type capture struct {
	mu      sync.Mutex
	records []string
}

func (c *capture) captured() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.records // want `^captured locks c\.mu but returns c\.records itself`
}

func TestCapture(t *testing.T) {
	var c capture
	if len(c.captured()) != 0 {
		t.Fatal("captured records")
	}
}
