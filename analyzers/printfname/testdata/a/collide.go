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

// A method whose advised name is a pointer-receiver method of its type is
// skipped: the lookup is addressable.
type ptrRecv struct{}

func (ptrRecv) Pt(format string, args ...any) {
	fmt.Printf(format, args...)
}

func (*ptrRecv) Ptf() {}

// A function whose advised name a nested scope declares is skipped: the local
// would hide the renamed function at its call.
func relay(format string, args ...any) {
	fmt.Printf(format, args...)
}

func Run() {
	relayf := func(format string, args ...any) { fmt.Printf(format, args...) }
	relay("x %d", 1)
	relayf("y")
}
