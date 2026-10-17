package a

// Test files are checked.
type fakeStore map[string][]byte

func (f *fakeStore) Load(k string) []byte { return (*f)[k] } // want `^fakeStore is a map type;`
