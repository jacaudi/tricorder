package a_test

import "fmt"

// An external test package is checked.
func extra(format string, args ...any) { // want `^extra is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
	fmt.Printf(format, args...)
}
