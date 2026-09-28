// Package up063 shows bidirectional channel parameters.
package up063

// Produce sends values.
func Produce(out chan int) { // UP-63: send-only use of a bidirectional param
	out <- 1
}

// Consume receives a value.
func Consume(in chan int) int { // UP-63: receive-only use of a bidirectional param
	return <-in
}
