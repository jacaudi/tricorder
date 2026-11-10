// Package ret has an interface beside two implementations, only returned.
package ret

// Store is declared beside memStore and fileStore and only returned.
type Store interface{ GetRet() }

type memStore struct{}

func (memStore) GetRet() {}

type fileStore struct{}

func (fileStore) GetRet() {}

// New returns an implementation as the interface.
func New(file bool) Store {
	if file {
		return fileStore{}
	}
	return memStore{}
}
