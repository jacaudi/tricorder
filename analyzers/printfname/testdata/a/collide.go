package a

import "fmt"

// A function whose advised name is declared is skipped.
func Dump(format string, args ...any) {
	fmt.Printf(format, args...)
}

func Dumpf() {}

// So is a method whose advised name is a method of its type, and one whose
// advised name is a field.
type store struct{ Setf int }

func (store) Put(format string, args ...any) {
	fmt.Printf(format, args...)
}

func (store) Putf() {}

func (store) Set(format string, args ...any) {
	fmt.Printf(format, args...)
}

// A method is not blocked by a package-level function of the advised name.
func (store) Emit(format string, args ...any) { // want `^Emit is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
	fmt.Printf(format, args...)
}

func Emitf() {}

// A function whose advised name another file imports as is skipped.
func trace(format string, args ...any) {
	fmt.Printf(format, args...)
}
