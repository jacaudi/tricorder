package a

import "time"

// Periods: a value scaled by a constant after time.Duration, or inside it.

func poll(timeout int) time.Duration { // want `^timeout holds a duration as int with no unit in its name; use time\.Duration, or at an external boundary name the unit \(timeoutMs, timeoutSec\) \(Uber: use time to handle time\)$`
	return time.Duration(timeout) * time.Second
}

func constantFirst(delay int64) time.Duration { // want `^delay holds a duration as int64 with no unit in its name; use time\.Duration, or at an external boundary name the unit \(delayMs, delaySec\)`
	return time.Second * time.Duration(delay)
}

func scaledInside(wait float64) time.Duration { // want `^wait holds a duration as float64 with no unit`
	return time.Duration(wait * float64(time.Second))
}

func constantInside(pause int64) time.Duration { // want `^pause holds a duration as int64 with no unit`
	return time.Duration(int64(time.Millisecond) * pause)
}

func chained(span int) time.Duration { // want `^span holds a duration`
	return time.Duration(span) * 24 * time.Hour
}

func parenthesized(gap int) time.Duration { // want `^gap holds a duration`
	return (time.Duration(gap)) * time.Minute
}

func converted(count int32) time.Duration { // want `^count holds a duration as int32`
	return time.Duration(int64(count)) * time.Second
}

// status has no unit: a one-word name is its own last word, and us is not
// a suffix of it.
func oneWord(status int) time.Duration { // want `^status holds a duration`
	return time.Duration(status) * time.Millisecond
}

// Config is reported at its field, once, though it flows twice.
type Config struct {
	Interval int // want `^Interval holds a duration as int with no unit in its name; use time\.Duration, or at an external boundary name the unit \(IntervalMs, IntervalSec\)`
	Name     string
}

func (c Config) every() time.Duration { return time.Duration(c.Interval) * time.Second }

func (c *Config) twice() time.Duration { return 2 * time.Duration(c.Interval) * time.Second }

var backoff = 3 // want `^backoff holds a duration as int`

func retry() time.Duration { return time.Duration(backoff) * time.Second }

// A named constant is reported with its default type.
const grace = 5 // want `^grace holds a duration as int with no unit`

func shutdown() time.Duration { return time.Duration(grace) * time.Second }

func local() time.Duration {
	n := 3 // want `^n holds a duration as int`
	return time.Duration(n) * time.Minute
}

// Box is generic: its field is reported once, at the declaration.
type Box[T any] struct {
	Hold int // want `^Hold holds a duration`
	V    T
}

func (b Box[T]) hold() time.Duration { return time.Duration(b.Hold) * time.Second }

// Instants: the first argument of time.Unix, UnixMilli or UnixMicro.

func created(created int64) time.Time { // want `^created holds a Unix time as int64 with no unit in its name; use time\.Time, or at an external boundary name the unit \(createdSec\) \(Uber: use time to handle time\)$`
	return time.Unix(created, 0)
}

func milli(stamp int64) time.Time { // want `^stamp holds a Unix time as int64 with no unit in its name; use time\.Time, or at an external boundary name the unit \(stampMs\)`
	return time.UnixMilli(stamp)
}

func micro(at int64) time.Time { // want `\(atUs\) \(Uber: use time to handle time\)$`
	return time.UnixMicro(at)
}

// Event is reported at its field.
type Event struct {
	At int64 // want `^At holds a Unix time as int64 with no unit in its name; use time\.Time, or at an external boundary name the unit \(AtSec\)`
}

func (e Event) when() time.Time { return time.Unix(e.At, 0) }

// The first flow chooses the message.
func both(mixed int64) (time.Duration, time.Time) { // want `^mixed holds a duration`
	return time.Duration(mixed) * time.Second, time.Unix(mixed, 0)
}

// A defined integer type is reported, printed by its name.
type Count int

// Seconds is a defined integer type whose name carries the unit.
type Seconds int

// Policy holds fields of defined integer types.
type Policy struct {
	Retry Count // want `^Retry holds a duration as Count with no unit in its name; use time\.Duration, or at an external boundary name the unit \(RetryMs, RetrySec\) \(Uber: use time to handle time\)$`
	// Only the field's name is checked, not its type's, so Wait is reported
	// though Seconds names the unit, on purpose (follow-up F12): a
	// time.Duration inside, the unit in the field's name at a boundary.
	Wait Seconds // want `^Wait holds a duration as Seconds with no unit in its name`
}

func (p Policy) retry() time.Duration { return time.Duration(p.Retry) * time.Second }

func (p Policy) wait() time.Duration { return time.Duration(p.Wait) * time.Second }
