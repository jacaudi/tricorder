// Package up033 shows an Example function in a non-test file and no examples in the package.
package up033 // UP-33: package has no Example tests

// Hello returns a greeting.
func Hello() string { return "hello" }

// ExampleHello shows how to call Hello.
func ExampleHello() { _ = Hello() } // UP-33: Example func in a non-test file
