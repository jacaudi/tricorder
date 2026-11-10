// Package clearloop reports a loop that deletes every key of a map or zeroes
// every element of a slice one at a time, which Go 1.21 clear does in one
// call (modern-go-guidelines; Phase 4 design §5.1).
package clearloop
