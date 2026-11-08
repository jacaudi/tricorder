//go:build go1.25

package a

import "fmt"

// printf does not classify interface methods in a file older than go1.26, even
// when the package assigns an implementer to the interface, so the interface
// is reported through its implementer.
type Oldie interface {
	Old(format string, args ...any) // want `^Old is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
}

type oldImpl struct{}

var _ Oldie = oldImpl{}

func (oldImpl) Old(format string, args ...any) {
	fmt.Printf(format, args...)
}
