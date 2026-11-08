package a

import "fmt"

// printf classifies a method of a named interface only when the package assigns
// an implementer to it. Without that the interface is reported through its
// implementer, and the implementer, which the interface fixes, is not.
type Sinker interface {
	Sink(format string, args ...any) // want `^Sink is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
}

type fileSink struct{}

func (fileSink) Sink(format string, args ...any) {
	fmt.Printf(format, args...)
}

// An implementer that is no wrapper leaves its interface alone.
type Muter interface {
	Mute(format string, args ...any)
}

type muted struct{}

func (muted) Mute(format string, args ...any) { _, _ = format, args }

// A method an interface embeds is reported where it is declared, once.
type Emitter interface {
	Emit2(format string, args ...any) // want `^Emit2 is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
}

type Closer2 interface {
	Emitter
	Close()
}

type emitting struct{}

func (emitting) Emit2(format string, args ...any) {
	fmt.Printf(format, args...)
}

func (emitting) Close() {}

// Each interface that declares the method is reported.
type Pub1 interface {
	Pub(format string, args ...any) // want `^Pub is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
}

type Pub2 interface {
	Pub(format string, args ...any) // want `^Pub is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
}

type publisher struct{}

func (publisher) Pub(format string, args ...any) {
	fmt.Printf(format, args...)
}

// An interface printf does classify is reported once, though its implementer
// matches it too.
type Notifier interface {
	Notify(format string, args ...any) // want `^Notify is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
}

type notifier struct{}

var _ Notifier = notifier{}

func (notifier) Notify(format string, args ...any) {
	fmt.Printf(format, args...)
}
