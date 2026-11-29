package a

import (
	"time"

	"ab"
)

// A name that ends in a unit word, a trailing underscore ending no word.

func units(timeoutMS, delaySec, waitSeconds, ms, intervalSecs, pollMin, lagNsec, TIMEOUT_MS, retry_ms, min_ int) []time.Duration {
	return []time.Duration{
		time.Duration(timeoutMS) * time.Millisecond,
		time.Duration(delaySec) * time.Second,
		time.Duration(waitSeconds) * time.Second,
		time.Duration(ms) * time.Millisecond,
		time.Duration(intervalSecs) * time.Second,
		time.Duration(pollMin) * time.Minute,
		time.Duration(lagNsec) * time.Nanosecond,
		time.Duration(TIMEOUT_MS) * time.Millisecond,
		time.Duration(retry_ms) * time.Millisecond,
		time.Duration(min_) * time.Minute,
	}
}

func epochs(createdSec, seenMs, atUs int64) []time.Time {
	return []time.Time{time.Unix(createdSec, 0), time.UnixMilli(seenMs), time.UnixMicro(atUs)}
}

// Already a time.Duration.
func scale(d time.Duration) time.Duration { return time.Duration(d) * 2 }

// Not scaled by a constant.

func bare(n int) time.Duration { return time.Duration(n) }

func added(n int) time.Duration { return time.Duration(n) + time.Second }

func byVariable(n int, d time.Duration) time.Duration { return time.Duration(n) * d }

func bothVariables(n, m int) time.Duration { return time.Duration(n * m) }

func divided(n int) time.Duration { return time.Duration(n / 1000) }

// Not an identifier or a selector.

func computed(s []int, f func() int) []time.Duration {
	return []time.Duration{time.Duration(len(s)) * time.Second, time.Duration(f()) * time.Second, time.Duration(s[0]) * time.Second}
}

// The second argument of time.Unix, and a method named Unix.

func nanos(n int64, t time.Time) (time.Time, int64) { return time.Unix(0, n), t.Unix() }

// Constants of a const block that uses iota.

type speed int

const (
	slow speed = iota + 1
	fast
)

func pace() time.Duration { return time.Duration(slow)*time.Second + time.Duration(fast)*time.Second }

// Loop variables.

func loops(xs []int) time.Duration {
	var total time.Duration
	for i := 0; i < 3; i++ {
		total += time.Duration(i) * time.Second
	}
	for attempt := range 3 {
		total += time.Duration(attempt) * time.Second
	}
	for _, x := range xs {
		total += time.Duration(x) * time.Second
	}
	return total
}

// Variables assigned from a time.Time's Unix methods, which revive
// epoch-naming reports.

func epochNamed(t time.Time) []time.Time {
	stamp := t.Unix()
	var milli int64
	milli = t.UnixMilli()
	var micro = t.UnixMicro()
	return []time.Time{time.Unix(stamp, 0), time.UnixMilli(milli), time.UnixMicro(micro)}
}

// A field declared in another module: ab's path has a's as a prefix, but
// not a's plus a slash.
func otherModule(r ab.Record) time.Duration { return time.Duration(r.Delay) * time.Second }

// Handwritten's field flows only in generated code.
type Handwritten struct {
	Lag int
}

// A field whose declared type is a type parameter is not an integer, though
// an instance's is.
type Span[T ~int | ~int64] struct {
	Len T
}

func spans(a Span[int], b Span[int64]) time.Duration {
	return time.Duration(a.Len)*time.Second + time.Duration(b.Len)*time.Second
}
