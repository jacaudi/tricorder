// Package nolintdupl reports a //nolint:dupl that is not go-standards
// §8.5's twin pattern: one directive on the line before package, whose
// reason names the twin file (and the test that keeps the two in step) or
// says the shapes match by coincidence. dupl ignores identifiers, so for
// twin files, its suppression covers the file; a directive anywhere else, or
// one with no twin named, hides drift between files meant to change
// together.
package nolintdupl
