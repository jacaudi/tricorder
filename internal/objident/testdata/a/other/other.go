// Package other declares functions whose names match fmt's.
package other

// T has a method named like a package-level function.
type T struct{}

// Sprintf is a method, so it is never a package-level function.
func (T) Sprintf(string) string { return "" }

// Sprintf has the name of fmt's function.
func Sprintf(string) string { return "" }

// Generic is called with an explicit type argument.
func Generic[V any](v V) V { return v }
