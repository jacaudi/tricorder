// Package ctxerr reports a function that takes a context.Context and returns
// no error but reads the context's Err, or calls a context-taking function
// that can fail, so the caller cannot see the cancellation or the failure
// (Google style: returning errors; Phase 5 design §7.9).
//
// It skips methods whose signature an imported interface fixes, such as a
// slog.Handler's Enabled, and test helpers that take a value that can stop
// the test.
//
// Known false positives (D153), each suppressed with
// //nolint:tricorder // ctxerr: <why>:
//   - a goroutine entry function, only ever started with go, which is told to
//     return an error that has nowhere to go (diyddns RetryLoop, runPruner);
//   - a function that returns its error inside a result struct, as diyddns
//     sendAdvisory returns Delivery{Err};
//   - a function whose job is to inspect cancellation, which gets the
//     cancellation message (diyddns causeOf, runStream, storeRejection; plan
//     ruling 29), or that reads ctx.Err() only to choose a log message (diyddns
//     service/grants.go:450).
package ctxerr
