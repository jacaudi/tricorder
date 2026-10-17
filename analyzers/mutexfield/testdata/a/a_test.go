package a

import "sync"

// Test files are checked.
type fake struct {
	mu *sync.Mutex // want `field mu is a \*sync.Mutex`
}
