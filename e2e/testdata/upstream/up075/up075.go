// Package up075 shows an exported struct embedding an exported type.
package up075

import "bytes"

// Log is an append-only log.
type Log struct {
	bytes.Buffer // UP-75: embedded type in an exported struct
}
