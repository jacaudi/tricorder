package a

import (
	"fmt"
	"testing"
)

// A test file is checked.
func helper(t *testing.T, format string, args ...any) { // want `^helper is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
	t.Helper()
	fmt.Printf(format, args...)
}
