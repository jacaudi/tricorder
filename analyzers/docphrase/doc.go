// Package docphrase reports doc comment wording the Go doc comment guide
// asks for otherwise: a bool function that does not "report whether", a
// deprecation notice that is not its own paragraph, and a note with no owner
// (Go doc comments: functions, deprecations, notes; Phase 5dg addendum §5.14,
// D166, D210, D217). gocritic deprecatedComment and godoclint deprecated
// report the other deprecation forms; godox is not enabled (D216).
package docphrase
