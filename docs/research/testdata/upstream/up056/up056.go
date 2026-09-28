// Package up056 shows a large channel buffer.
package up056

// Queue returns a work queue.
func Queue() chan int {
	return make(chan int, 64) // UP-56: buffer size not 0 or 1
}
