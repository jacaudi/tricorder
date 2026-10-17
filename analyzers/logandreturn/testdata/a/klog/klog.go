// Package klog is a minimal offline stub of k8s.io/klog/v2 for tests.
package klog

// ErrorS mirrors klog.ErrorS.
func ErrorS(err error, msg string, keysAndValues ...any) {}

// Exit mirrors klog.Exit.
func Exit(args ...any) {}
