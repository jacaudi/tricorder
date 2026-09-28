// Package up061 shows a fire-and-forget goroutine.
package up061

import "time"

// Start begins background polling.
func Start(poll func()) {
	go func() { // UP-61: goroutine with no exit and no way to wait
		for {
			poll()
			time.Sleep(time.Second)
		}
	}()
}
