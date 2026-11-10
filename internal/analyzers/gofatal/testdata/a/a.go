package a

import (
	"sync"
	"testing"
)

// Check is a test helper in a non-test file: gofatal checks every file.
func Check(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {
		t.FailNow() // want `^t\.FailNow\(\) inside a wg\.Go goroutine`
	})
	wg.Wait()
}
