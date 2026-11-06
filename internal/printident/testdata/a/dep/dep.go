// Package dep declares printf wrappers that package a calls.
package dep

import "fmt"

// Warnf prints a warning.
func Warnf(format string, args ...any) {
	fmt.Printf(format, args...) // want `^Printf printf lead=0 ops=0 spread=true verbs=-$`
}

// Tracef prints prefix and then the message.
func Tracef[T any](prefix T, format string, args ...any) {
	fmt.Print(prefix)           // want `^Print print lead=0 ops=1 spread=false verbs=-$`
	fmt.Printf(format, args...) // want `^Printf printf lead=0 ops=0 spread=true verbs=-$`
}
