// Package printfstyle reports three printf-call style faults, in every call
// that printf's analyzer classifies as a print or printf function, wrappers
// included (Phase 5c addendum §5.1):
//   - a hand-quoted '%s' or "%s" whose operand %q prints as the same text,
//     except in fmt.Sprintf and fmt.Appendf, whose output often feeds SQL or
//     a shell (Google style: use %q);
//   - a format held in a local, or unexported package-level, variable that
//     could be const (Uber: format strings outside Printf);
//   - a call with nothing to format, or exactly "%v" with one operand, whose
//     callee has a non-f sibling, except Errorf (C08) and fmt.Sprintf (S1039,
//     perfsprint) (Google style: logging).
//
// It checks _test.go files too.
//
// Known false positives (D153), each suppressed with
// //nolint:tricorder // printfstyle: <why>:
//   - a human-output call whose text is a protocol or another language's
//     literal, such as log.Printf("SET x='%s'", v);
//   - a wrapper sibling that formats differently from its f form;
//   - "%v" on a testing callee whose operand's text ends in a newline;
//   - an unexported package-level format variable reassigned only in a
//     _test.go file, which the non-test pass cannot see.
//
// Known miss: a call through a local func-literal wrapper, as in
// logf := func(format string, args ...any) {…}; printf's Result classifies
// functions (*types.Func) only, so it cannot be asked about the variable.
package printfstyle
