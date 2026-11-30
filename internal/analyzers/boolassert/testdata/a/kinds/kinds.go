// Package kinds declares constants and types for the boolassert testdata in
// another package.
package kinds

import "time"

// Untyped is an untyped rune constant: its default type is rune.
const Untyped = 'x'

// Kind is an exported named string type.
type Kind string

// level is unexported: no other package can name it.
type level int

// Resp carries a level.
type Resp struct{ Level level }

// Get returns a Resp.
func Get() Resp { return Resp{Level: 2} }

// Levels returns levels.
func Levels() []level { return []level{1, 2} }

// Timeout returns a time.Duration, a type of a package a caller may not import.
func Timeout() time.Duration { return 5 }

// lvl is an unexported alias.
type lvl = int8

// Small returns an lvl.
func Small() lvl { return 1 }
