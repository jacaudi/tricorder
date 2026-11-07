// Package gotwant reports a failure message of a stdlib test that says
// expected or actual, or prints want before got (Phase 5dg addendum §5.4;
// Go test comments: got before want; Google style: got before want). It
// reads the constant format of Errorf and Fatalf, or the first operand of
// Error and Fatal, on a *testing.T, *testing.B or testing.TB. It checks
// _test.go files only. Testify's assertions are covered by testifylint's
// expected-actual.
package gotwant
