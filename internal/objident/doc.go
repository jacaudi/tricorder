// Package objident identifies the object an expression or a call denotes,
// for the analyzers that match predeclared identifiers, named constants and
// package-level functions, the package name an import binds and whether it
// renames the package, what a name a suggestion writes would denote where
// it is written, which declared functions are used as values, which calls
// run a function argument in a new goroutine, and the declaration of each
// declared function.
package objident
