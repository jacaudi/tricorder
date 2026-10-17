// Package errstring reports three error-string faults in errors.New and
// fmt.Errorf calls with a constant format: a trailing "?" (Go code review
// comments: error strings), a wrap that starts with filler such as "failed
// to" (Uber: error wrapping), and a %w that is not at the end of the format
// (Google best practices: placement of %w), except a package-level sentinel
// wrapped as a category (Phase 5 design §6.8).
//
// Other trailing punctuation is left to revive's error-strings and
// staticcheck's ST1005. It checks _test.go files too.
package errstring
