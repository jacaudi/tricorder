package a

import "fmt"

// A printf wrapper whose name lacks f is reported.
func Logw(format string, args ...any) { // want `^Logw is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
	fmt.Printf(format, args...)
}

// The f suffix is what the rule asks for.
func Logf(format string, args ...any) {
	fmt.Printf(format, args...)
}

// An errorf wrapper is reported.
func Wrap(format string, args ...any) error { // want `^Wrap is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
	return fmt.Errorf(format, args...)
}

// A wrapper with results is reported; goprintffuncname missed these.
func Message(format string, args ...any) string { // want `^Message is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
	return fmt.Sprintf(format, args...)
}

// A wrapper whose format parameter is not named format is reported.
func Note(text string, args ...any) { // want `^Note is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
	fmt.Printf(text, args...)
}

// An unexported wrapper is reported.
func shout(format string, args ...any) { // want `^shout is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
	fmt.Printf(format, args...)
}

// A wrapper of a wrapper is one too.
func Outer(format string, args ...any) { // want `^Outer is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
	Logf(format, args...)
}

// A generic function is reported.
func Generic[T any](v T, format string, args ...any) { // want `^Generic is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
	fmt.Printf(format, args...)
}

// A capital F is not the suffix printf's analyzer reads, and Logf is taken.
func LogF(format string, args ...any) {
	fmt.Printf(format, args...)
}

// A capital F is reported when the lower-case name is free.
func AlertF(format string, args ...any) { // want `^AlertF is a printf wrapper; end its name with f \(Uber: naming printf style functions\)$`
	fmt.Printf(format, args...)
}

// A print-kind wrapper has no format to name.
func Say(args ...any) {
	fmt.Print(args...)
}

// A function that takes a format but does not print it is no wrapper.
func Unused(format string, args ...any) {
	_, _ = format, args
}

// A function literal is not a declaration; nothing is reported.
var quiet = func(format string, args ...any) {
	fmt.Printf(format, args...)
}

// A blank function is never declared in a scope; nothing is reported.
func _(format string, args ...any) {
	fmt.Printf(format, args...)
}
