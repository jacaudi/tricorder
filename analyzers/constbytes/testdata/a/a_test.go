package a

import (
	"io"
	"testing"
)

// Test files are checked.
func TestWrite(t *testing.T) {
	for range 3 {
		io.Discard.Write([]byte("test")) // want `^\[\]byte\("test"\) allocates`
	}
}
