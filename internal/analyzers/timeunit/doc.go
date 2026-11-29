// Package timeunit reports an integer or float, with no unit in its name,
// that holds a period or an instant: it is converted with time.Duration(x)
// and scaled by a constant, or passed to time.Unix, time.UnixMilli or
// time.UnixMicro. Use time.Duration or time.Time, or at an external boundary
// name the unit (Uber: use time to handle time; Phase 5c addendum §5.7).
//
// A name has a unit when its last word (nameident.Words: split at case
// changes and underscores, a run of capitals counting as one, as in timeoutMS
// and TIMEOUT_MS) is a unit of time such as ms, sec or minutes. Constants
// of a const block that uses iota, loop variables and variables assigned from
// a time.Time's Unix methods, which revive epoch-naming reports, are skipped.
// A declaration in this package is reported where it is declared. A field or
// package-level variable of another package of the same module is reported
// at the first conversion in each package that converts it (D193); one in
// another module is skipped.
//
// A field of a defined type whose name carries the unit (type Seconds int) is
// reported on purpose: inside the program the value should be a
// time.Duration, and at an external boundary the field's own name carries the
// unit (Uber: "include the unit in the name of the field").
//
// Known false positives (D153), each suppressed with
// //nolint:tricorder // timeunit: <why>:
//   - a wire or SQL field whose name is fixed elsewhere: rename the Go field
//     only, or suppress;
//   - a count used as a scale, as in time.Duration(attempt) * time.Second;
//   - a field declared in a generated file of another package, still
//     reported where it is converted.
//
// A finding for another package's declaration is suppressed at each
// converting package's conversion.
package timeunit
