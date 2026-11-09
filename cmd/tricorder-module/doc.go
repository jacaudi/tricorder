// Tricorder-module checks a Go module against go-tricorder's module-wide
// rules: the checks a one-package linter cannot make, such as counting an
// interface's implementations across packages. Run it inside the module, with
// no arguments; tricorder-module --help lists the flags.
package main
