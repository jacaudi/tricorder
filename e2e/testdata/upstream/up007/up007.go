// Package up007 shows a one-method interface not named with -er.
package up007

// Reading reads bytes.
type Reading interface { // UP-7: one-method interface not named Reader
	Read(p []byte) (int, error)
}

// Consume reads once from r.
func Consume(r Reading) (int, error) {
	buf := make([]byte, 8)
	return r.Read(buf)
}
