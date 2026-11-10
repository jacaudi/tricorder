// Package a holds testpanic's analysistest cases.
package a

// Parse panics in a non-test file, which is libpanic's concern.
func Parse(s string) int {
	if s == "" {
		panic("empty")
	}
	return len(s)
}
