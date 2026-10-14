package fixture

// Prune drops the negative entries of m; deletefunc wants maps.DeleteFunc.
func Prune(m map[string]int) {
	for k, v := range m {
		if v < 0 {
			delete(m, k)
		}
	}
}
