// Package use converts values declared in package decl.
package use

import (
	"time"

	"a/decl"
)

func seen(s decl.Store) time.Time {
	return time.Unix(s.Seen, 0) // want `^decl\.Store\.Seen \(declared in decl\.go:8\) holds a Unix time as int64 with no unit in its name; use time\.Time, or at an external boundary name the unit \(SeenSec\) \(Uber: use time to handle time\)$`
}

// The first conversion in the package is reported, and only that one.
func seenAgain(s decl.Store) time.Time { return time.Unix(s.Seen, 0) }

func ttl(s *decl.Store) time.Duration {
	return time.Duration(s.TTL) * time.Second // want `^decl\.Store\.TTL \(declared in decl\.go:9\) holds a duration as int with no unit in its name; use time\.Duration, or at an external boundary name the unit \(TTLMs, TTLSec\) \(Uber: use time to handle time\)$`
}

// A promoted field is named with the struct that declares it.
func every(s decl.Store) time.Duration {
	return time.Duration(s.Every) * time.Second // want `^decl\.Base\.Every \(declared in decl\.go:16\) holds a duration`
}

func wait(b decl.Box[string]) time.Duration {
	return time.Duration(b.Wait) * time.Second // want `^decl\.Box\.Wait \(declared in decl\.go:21\) holds a duration`
}

func backoff() time.Duration {
	return time.Duration(decl.Backoff) * time.Second // want `^decl\.Backoff \(declared in decl\.go:26\) holds a duration as int`
}

// A field of an unnamed struct is named with its package.
func pause() time.Duration {
	return time.Duration(decl.Anon.Pause) * time.Second // want `^decl\.Pause \(declared in decl\.go:32\) holds a duration`
}

// Not reported: a constant of another package, and a unit-suffixed field.
func skipped(s decl.Store) []time.Duration {
	return []time.Duration{time.Duration(decl.Grace) * time.Second, time.Duration(s.AgeMs) * time.Millisecond}
}
