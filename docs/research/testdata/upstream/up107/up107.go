// Package up107 passes format strings that are not constants.
package up107

import "fmt"

// Greet greets name with a format held in a variable.
func Greet(name string) string {
	format := "hello %s" // UP-107: format string in a variable, not a const
	return fmt.Sprintf(format, name)
}

// Echo formats msg as its own format string.
func Echo(msg string) string {
	return fmt.Sprintf(msg) // UP-107: non-constant format with no args
}
