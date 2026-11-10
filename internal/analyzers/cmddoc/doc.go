// Package cmddoc reports a package main doc comment that does not start with
// the command name (Go doc comments: commands; Phase 5dg addendum §5.13, D158).
// godoclint, revive package-comments and staticcheck ST1000 do not check a
// package main doc's first word.
package cmddoc
