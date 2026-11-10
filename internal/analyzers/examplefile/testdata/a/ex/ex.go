// Package ex holds Example functions in a production file.
package ex

import "unicode/utf8"

// Example is the package example.
func Example() {} // want `^example Example is in a production file; move it to a _test\.go file \(Google style: examples\)$`

// Example_suffix is a suffixed example.
func Example_suffix() {} // want `^example Example_suffix is in a production file; move it to a _test\.go file \(Google style: examples\)$`

// ExampleFoo is an example for Foo.
func ExampleFoo() {} // want `^example ExampleFoo is in a production file; move it to a _test\.go file \(Google style: examples\)$`

// ExampleFoo_bar is an example for Foo's bar.
func ExampleFoo_bar() {} // want `^example ExampleFoo_bar is in a production file; move it to a _test\.go file \(Google style: examples\)$`

// ExampleÜber starts with a non-lower-case rune after the prefix.
func ExampleÜber() {} // want `^example ExampleÜber is in a production file; move it to a _test\.go file \(Google style: examples\)$`

// Example1 starts with a digit, which go test also takes for an example.
func Example1() {} // want `^example Example1 is in a production file; move it to a _test\.go file \(Google style: examples\)$`

// Examplefoo continues in lower case, so go test does not run it.
func Examplefoo() {}

// Exampleé continues in a lower-case non-ASCII rune, which go test does not run.
func Exampleé() {}

// Examples is lower case after the prefix.
func Examples() {}

// ExampleParams takes a parameter, so it is not an example.
func ExampleParams(n int) { _ = n }

// ExampleResult returns a value, so it is not an example.
func ExampleResult() int { return utf8.UTFMax }

// ExampleEmptyResults has an empty result list, which is no result at all.
func ExampleEmptyResults() () {} // want `^example ExampleEmptyResults is in a production file; move it to a _test\.go file \(Google style: examples\)$`

// ExampleGeneric has type parameters, so it is not an example.
func ExampleGeneric[T any]() {}

// ExampleBodyless has no body, so it is not an example.
func ExampleBodyless()

// ExampleVar is a variable, not a function declaration.
var ExampleVar = func() {}

// T has methods named like examples.
type T struct{}

// Example is a method, not an example.
func (T) Example() {}

// ExampleFoo is a method, not an example.
func (*T) ExampleFoo() {}

// Helper is not an example.
func Helper() {}
