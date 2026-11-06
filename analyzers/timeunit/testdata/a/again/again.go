// Package again converts a field package use converts too: each package
// reports its own first conversion.
package again

import (
	"time"

	"a/decl"
)

func seen(s decl.Store) time.Time {
	return time.Unix(s.Seen, 0) // want `^decl\.Store\.Seen \(declared in decl\.go:8\) holds a Unix time`
}
