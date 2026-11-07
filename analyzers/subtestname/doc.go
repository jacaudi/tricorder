// Package subtestname reports a t.Run or b.Run subtest name that contains a
// space, a slash or a non-printing character (Phase 5dg addendum §5.1;
// Google style: subtest names). The name is read from a constant string
// argument, from the name field of a table-driven test's row, or from the
// key of a map table. It checks _test.go files only.
package subtestname
