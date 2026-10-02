// Package cobractx reports a cobra handler that calls context.Background or
// context.TODO instead of cmd.Context() (Google Go best practices: complex
// command-line interfaces).
package cobractx
