package fixture

// Reset empties m; clearloop wants clear(m).
func Reset(m map[string]int) {
	for k := range m {
		delete(m, k)
	}
}
