// Package typednilerr reports a concrete error value that may be nil stored in
// an error, where err != nil is then true, and an exported function whose last
// result is a concrete error type (Google style: returning errors). It exports
// the nonNil object fact, so a call of a function that never returns nil, in
// this package or another, is not reported.
package typednilerr
