// Package errunwrap reports a struct error type that holds a cause in an
// error field but has no Unwrap method, so errors.Is and errors.As cannot
// reach the cause (Effective Go: errors; Phase 5 design §6.3). An Is(error)
// bool or As(any) bool method also counts, as errors.Is and errors.As call it.
package errunwrap
