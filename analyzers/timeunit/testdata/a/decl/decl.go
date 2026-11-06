// Package decl declares the values package use converts to time values.
package decl

import "time"

// Store is a stored record.
type Store struct {
	Seen  int64
	TTL   int // want `^TTL holds a duration as int with no unit in its name`
	AgeMs int
	Base
}

// Base is embedded in Store.
type Base struct {
	Every int
}

// Box is generic.
type Box[T any] struct {
	Wait int
	V    T
}

// Backoff is a package-level variable.
var Backoff = 2

// Grace is a constant: one declared in another package is skipped.
const Grace = 5

// Anon is a variable of an unnamed struct type.
var Anon struct{ Pause int }

// Lease converts TTL in this package too, so TTL is also reported here.
func (s Store) Lease() time.Duration { return time.Duration(s.TTL) * time.Second }

// Record is an alias of Store, whose fields are named with Store.
type Record = Store
