// Package up073 shows producer-side interfaces, interface returns and exported test doubles.
package up073

// Store is the storage API, declared next to its implementation for mocking.
type Store interface { //nolint:tricorder // ifacename: incidental, not UP-7 evidence; UP-73: producer-side interface "for mocking"
	Get(key string) (string, error)
}

// DBStore is the real Store.
type DBStore struct {
	Rows map[string]string
}

// Get returns the row for key.
func (d *DBStore) Get(key string) (string, error) { return d.Rows[key], nil }

// Cache is the cache API returned by NewCache.
type Cache interface { //nolint:tricorder // ifacename: incidental, not UP-7 evidence
	Lookup(key string) string
}

type memCache struct {
	m map[string]string
}

func (c *memCache) Lookup(key string) string { return c.m[key] }

// NewCache returns an empty Cache.
func NewCache() Cache { // UP-73: returns a same-package interface, not the concrete type
	return &memCache{m: map[string]string{}}
}

// FakeStore is a test double for Store.
type FakeStore struct { // UP-73: exported test double in production code
	Value string
}

// Get returns the canned value.
func (f FakeStore) Get(string) (string, error) { return f.Value, nil }
