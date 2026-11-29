package a

import (
	"fmt"

	"a/foreign/iface"
)

// Logger collects messages.
type Logger struct{ lines []string }

// A method wrapper is reported at the method name.
func (l *Logger) Log(format string, args ...any) { // want `^Log is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

// A value receiver is reported too.
func (Logger) Warn(format string, args ...any) { // want `^Warn is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
	fmt.Printf(format, args...)
}

// A method of a generic type is reported.
type Box[T any] struct{ v T }

func (b Box[T]) Show(format string, args ...any) { // want `^Show is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
	fmt.Printf(format, args...)
}

// A method an imported interface declares is fixed by it.
type sink struct{}

var _ iface.Logger = sink{}

func (sink) Record(format string, args ...any) {
	fmt.Printf(format, args...)
}

// A named interface's method is reported once, at the interface; a same-package
// implementer's is not.
type Tracer interface {
	Trace(format string, args ...any) // want `^Trace is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
}

type tracer struct{}

var _ Tracer = tracer{}

func (tracer) Trace(format string, args ...any) {
	fmt.Printf(format, args...)
}

// A method of another signature is fixed by nothing.
type other struct{}

func (other) Trace(n int, format string, args ...any) { // want `^Trace is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
	fmt.Printf(format, args...)
}

// A method that overrides an embedded one is skipped; renaming it would drop
// the override. The embedded one is reported where it is declared.
type base struct{}

func (base) Out(format string, args ...any) { // want `^Out is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
	fmt.Printf(format, args...)
}

type derived struct{ base }

func (derived) Out(format string, args ...any) {
	fmt.Printf(format, args...)
}

// A generic interface fixes only the types that satisfy its constraint:
// Sink[int] does not instantiate, so intSink's wrapper is its own.
type Sink[T fmt.Stringer] interface {
	Put(v T, format string, args ...any)
}

type intSink struct{}

func (intSink) Put(v int, format string, args ...any) { // want `^Put is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
	fmt.Printf(format, args...)
}
