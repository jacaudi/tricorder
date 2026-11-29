// Package ctxerr reports a function that takes a context.Context and returns
// no error but reads the context's Err, or calls a context-taking function
// that can fail, so the caller cannot see the cancellation or the failure
// (Google style: returning errors; Phase 5 design §7.9).
//
// It skips methods whose signature an imported interface fixes, such as a
// slog.Handler's Enabled, and test helpers that take a value that can stop
// the test. A method that satisfies an interface its consumer declares, in a
// package this one does not import, is reported on purpose: return the error,
// and change the consumer's interface with it (go-standards §12: the
// implementation just satisfies it).
//
// A function the package's non-test code only ever starts with go (at least
// one go statement, and no other reference) is told to return the error and
// start with Go on a zero-value errgroup.Group, whose Wait blocks until it
// returns and returns the error (go-standards §13; amends D181). The analyzer
// sees one package, so an exported function started from another package
// (diyddns RetryLoop) gets the plain advice.
//
// Known false positives (D153), each suppressed with
// //nolint:tricorder // ctxerr: <why>:
//   - a function that returns its error inside a result struct, as diyddns
//     sendAdvisory returns Delivery{Err};
//   - a function whose job is to inspect cancellation, which gets the
//     cancellation message (diyddns causeOf, runStream, storeRejection; plan
//     ruling 29), or that reads ctx.Err() only to choose a log message (diyddns
//     service/grants.go:450).
package ctxerr
