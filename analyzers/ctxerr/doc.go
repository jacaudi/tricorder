// Package ctxerr reports a function that takes a context.Context and returns
// no error but reads the context's Err, or calls a context-taking function
// that can fail, so the caller cannot see the cancellation or the failure
// (Google style: returning errors; Phase 5 design §7.9).
//
// It skips methods whose signature an imported interface fixes, such as a
// slog.Handler's Enabled, and test helpers that take a value that can stop
// the test.
package ctxerr
