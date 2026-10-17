// Package zerolog is a minimal offline stub of github.com/rs/zerolog for tests.
package zerolog

// Event mirrors zerolog.Event.
type Event struct{}

// Err mirrors zerolog.Event.Err.
func (e *Event) Err(err error) *Event { return e }

// Msg mirrors zerolog.Event.Msg.
func (e *Event) Msg(msg string) {}
