// Package rulesurl is the one place that knows where RULES.md lives: every finding URL
// is built here, so moving the file changes one constant. It imports only the standard
// library, so the golangci-lint plugin build stays small.
package rulesurl
