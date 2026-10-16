package fixture

import "sync"

var (
	nameOnce sync.Once
	name     string
)

// Name computes the name once; oncefunc wants sync.OnceValue.
func Name() string {
	nameOnce.Do(func() { name = "fixture" })
	return name
}
