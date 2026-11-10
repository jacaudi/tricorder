// Package emptyslice reports a nil comparison used as a slice emptiness test
// (Phase 5dg addendum §5.6, D208; Uber: nil is a valid slice; Google style:
// nil slices). It reports only a variable the function owns, whose type is an
// unnamed slice type and whose value no call in the function assigns, so a
// nil that carries meaning stays unreported.
package emptyslice
