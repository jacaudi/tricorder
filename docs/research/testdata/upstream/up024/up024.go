// Package up024 shows blank imports in a library package.
//
// The first blank import below (image/gif) carries no comment, so it is the
// "blank import outside main/tests" clause; a trailing clause marker would
// count as a justifying comment for revive blank-imports.
package up024

import (
	_ "image/gif"
	_ "image/png" // UP-24: blank import in a library, with a justifying comment
)

// Formats is the number of image formats this package registers.
func Formats() int { return 2 }
