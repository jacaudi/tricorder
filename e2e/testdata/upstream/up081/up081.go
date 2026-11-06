// Package up081 shows a type alias that is not a migration aid.
package up081

import "bytes"

// Buffer is a byte buffer.
type Buffer = bytes.Buffer // UP-81 not reported (D194): cross-package alias, the migration and re-export shape (control)

// ID names a user.
type ID = string // UP-81: alias of a basic type gives no type safety
