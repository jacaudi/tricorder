// Package boolassert reports a bool assertion, matryer/is's True or
// testify's True and False (False as True of the negation), whose argument
// is a comparison, a strings.Contains, strings.HasPrefix, strings.HasSuffix
// or slices.Contains call, or an && condition: its failure hides the value
// that failed (go-standards §8.2; Go code review: useful test failures). It
// also reports matryer/is's True whose argument's source text has a %,
// which matryer/is prints garbled (matryer/is#63). It is gotwant's sibling:
// gotwant checks the text of hand-written failure messages, boolassert the
// assertions that print none. It checks _test.go files only.
package boolassert
