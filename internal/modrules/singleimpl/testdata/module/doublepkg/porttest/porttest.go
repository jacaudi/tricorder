// Package porttest holds test doubles.
package porttest

// Fake implements doublepkg.Port without importing it.
type Fake struct{}

// DoDouble implements doublepkg.Port.
func (Fake) DoDouble() {}
