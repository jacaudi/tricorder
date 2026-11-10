// Package use runs in GOPATH mode, where the pass's module has no path, so a
// declaration in another package is skipped.
package use

import (
	"time"

	"decl"
)

func seen(s decl.Store) time.Time { return time.Unix(s.Seen, 0) }

// A declaration in this package is still reported.
func poll(timeout int) time.Duration { // want `^timeout holds a duration`
	return time.Duration(timeout) * time.Second
}
