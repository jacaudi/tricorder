// Package timeunit reports an integer or float, with no unit in its name,
// that holds a period or an instant: it is converted with time.Duration(x)
// and scaled by a constant, or passed to time.Unix, time.UnixMilli or
// time.UnixMicro. Use time.Duration or time.Time, or at an external boundary
// name the unit (Uber: use time to handle time; Phase 5c addendum §5.7).
//
// A name has a unit when its last camel-case word, a run of capitals counting
// as one (timeoutMS), or the part after its last underscore (TIMEOUT_MS), is
// a unit of time such as ms, sec or minutes. Constants
// of a const block that uses iota, loop variables and variables assigned from
// a time.Time's Unix methods, which revive epoch-naming reports, are skipped.
// A declaration in this package is reported where it is declared. A field or
// package-level variable of another package of the same module is reported
// at the first conversion in each package that converts it (D193); one in
// another module is skipped.
//
// Known false positives (D153), each suppressed with
// //nolint:tricorder // timeunit: <why>:
//   - a wire or SQL field whose name is fixed elsewhere: rename the Go field
//     only, or suppress;
//   - a count used as a scale, as in time.Duration(attempt) * time.Second;
//   - a field of a defined type whose name carries the unit (type Seconds
//     int), since only the declaration's own name is checked: suppress, or
//     rename;
//   - a field declared in a generated file of another package, still
//     reported where it is converted.
//
// A finding for another package's declaration is suppressed at each
// converting package's conversion.
package timeunit
