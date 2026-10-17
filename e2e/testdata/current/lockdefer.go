package fixture

import "sync"

// lockdeferPop returns while still holding mu; lockdefer wants a deferred unlock.
func lockdeferPop(mu *sync.Mutex, m map[string]int, k string) (int, bool) {
	mu.Lock()
	v, ok := m[k]
	if !ok {
		return 0, false
	}
	delete(m, k)
	mu.Unlock()
	return v, true
}
