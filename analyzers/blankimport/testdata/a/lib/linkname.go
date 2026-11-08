package lib

import _ "unsafe" // for go:linkname

//go:linkname nanotime runtime.nanotime
func nanotime() int64

// Now returns the runtime clock.
func Now() int64 { return nanotime() }
