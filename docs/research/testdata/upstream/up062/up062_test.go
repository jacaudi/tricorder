// Package up062 shows t.Fatal from a spawned goroutine.
package up062

import (
	"sync"
	"testing"
)

func TestSpawn(t *testing.T) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		t.Fatal("boom") // UP-62: t.Fatal in a goroutine
	}()
	<-done
	stop := make(chan struct{})
	go func() {
		defer close(stop)
		t.FailNow() // UP-62: t.FailNow in a goroutine
	}()
	<-stop
	var wg sync.WaitGroup
	wg.Go(func() {
		t.Fatal("boom") // UP-62: t.Fatal in a wg.Go goroutine
	})
	wg.Wait()
}
