package a

import "testing"

// Test files are checked.
func TestSignal(t *testing.T) {
	finished := make(chan bool) // want `^chan bool finished only signals:`
	go func() { finished <- true }()
	<-finished
}
