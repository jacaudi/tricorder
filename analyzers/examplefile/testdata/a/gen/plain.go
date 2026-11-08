// Package gen also has a hand-written file.
package gen

// ExamplePlain is reported even next to a generated file.
func ExamplePlain() {} // want `^example ExamplePlain is in a production file; move it to a _test\.go file \(Google style: examples\)$`
