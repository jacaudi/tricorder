// Package withfake has an interface beside one production implementation and a fake.
package withfake

// Store is declared beside memStore; its other implementation is a test fake.
type Store interface{ GetWithfake() }

type memStore struct{}

func (memStore) GetWithfake() {}

// New returns the production implementation as the interface.
func New() Store { return memStore{} }
