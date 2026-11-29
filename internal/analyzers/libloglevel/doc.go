// Package libloglevel reports library code that logs at Info or above
// through slog (go-standards §7): Log and LogAttrs at a constant level, and
// Info, Warn and Error by name.
//
// Package main, packages in a cmd/ directory of their module and _test.go
// files are not library code and are not checked.
package libloglevel
