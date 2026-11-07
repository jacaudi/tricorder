// Package fieldcompare reports a test that compares two structs field by
// field and a test that compares marshaled JSON bytes (Phase 5dg addendum
// §5.5; Go test comments: compare full structures, compare stable results;
// Google style: full structure comparisons). It checks _test.go files only.
package fieldcompare
