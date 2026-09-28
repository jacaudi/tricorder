// Package up088 shows new(T) and empty map literals.
package up088

// Box holds a value.
type Box struct {
	V int
}

// NewBox allocates a Box.
func NewBox() *Box {
	return new(Box) // UP-88: new(T) instead of &T{}
}

// Index builds an empty index.
func Index() map[string]int {
	m := map[string]int{} // UP-88: empty map literal instead of make
	return m
}
