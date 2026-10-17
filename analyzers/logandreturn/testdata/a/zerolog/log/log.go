// Package log is a minimal offline stub of github.com/rs/zerolog/log for tests.
package log

import "github.com/rs/zerolog"

// Error mirrors log.Error.
func Error() *zerolog.Event { return &zerolog.Event{} }

// Fatal mirrors log.Fatal.
func Fatal() *zerolog.Event { return &zerolog.Event{} }
