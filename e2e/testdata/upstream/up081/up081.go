// Package up081 shows a type alias that is not a migration aid.
package up081

import "bytes"

// Buffer is a byte buffer.
type Buffer = bytes.Buffer // UP-81: type alias not used for migration
