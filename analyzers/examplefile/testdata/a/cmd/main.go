// Command cmd holds an Example function in package main.
package main

func main() {}

// ExampleMain is reported: package main is not exempt.
func ExampleMain() {} // want `^example ExampleMain is in a production file; move it to a _test\.go file \(Google style: examples\)$`
