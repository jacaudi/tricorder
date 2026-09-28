// Package up030 shows malformed deprecation notices.
package up030

// Upper returns one.
//
// DEPRECATED: use Two.
func Upper() int { return 1 } // UP-30: DEPRECATED in capitals

// Dot returns one.
//
// Deprecated. Use Two.
func Dot() int { return 1 } // UP-30: "Deprecated." instead of "Deprecated: "

// At returns one.
//
// @deprecated use Two.
func At() int { return 1 } // UP-30: @deprecated

// Inline returns one. Deprecated: use Two.
func Inline() int { return 1 } // UP-30: notice mid-line, not its own paragraph

// NextLine returns one.
// Deprecated: use Two.
func NextLine() int { return 1 } // UP-30: notice on the next line, not its own paragraph

// Two returns two.
func Two() int { return 2 }
