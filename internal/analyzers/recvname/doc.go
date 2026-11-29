// Package recvname reports a receiver named me and a receiver that does not
// abbreviate its type (Go code review comments: receiver names; Google style:
// receiver names; Phase 5dg addendum §5.17, D212). revive receiver-naming owns
// the length limit, the blank receiver, and this and self.
package recvname
