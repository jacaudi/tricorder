// Package up035 plants an error string that does not name its origin (UP-35).
package up035

import "errors"

// ErrUnknownFormat is returned for an unrecognized input format.
var ErrUnknownFormat = errors.New("unknown format") // UP-35: no origin prefix
