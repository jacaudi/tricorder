// Package uuid stubs the parts of github.com/google/uuid that mustcall's
// tests call.
package uuid

// UUID is a stand-in for uuid.UUID.
type UUID [16]byte

// NewV7 returns a new UUID.
func NewV7() (UUID, error) { return UUID{}, nil }

// Must returns u, or panics when err is non-nil.
func Must(u UUID, err error) UUID {
	if err != nil {
		panic(err)
	}
	return u
}
