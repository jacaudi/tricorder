// Package logandreturn reports an error that a logging call logs and a later
// return in the same statement list also returns, so every caller up the
// stack logs it again (Uber: handle errors once; Phase 5 design §6.2).
//
// A logging call is a call of a function or method declared in log,
// log/slog, zap, logr, logrus, zerolog or klog, other than those that stop
// the program or build a logger (Fatal*, Panic*, Exit*, New*, Set*, With*,
// Default*). testing's t.Log is not a logger.
package logandreturn
