// Package mainexit reports a func main that exits in more than one place
// (Uber: exit once), and a cobra main whose every Execute error exits with
// the same code instead of being decoded once with errors.As or errors.Is
// (go-standards §6.3; Phase 5 design §6.6).
//
// Exits outside func main are left to revive's deep-exit. It does not check
// _test.go files.
package mainexit
