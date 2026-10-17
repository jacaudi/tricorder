// Package libloglevel reports library code that logs at Info or above
// through slog's Log and LogAttrs, which take the level as an argument
// (go-standards §7). forbidigo reports slog.Info, Warn and Error by name.
//
// Package main, packages in a cmd/ directory of their module and _test.go
// files are not library code and are not checked.
package libloglevel
