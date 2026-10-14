package fixture

// Find returns the index of name in names; sliceindex wants slices.Index.
func Find(names []string, name string) int {
	for i, n := range names {
		if n == name {
			return i
		}
	}
	return -1
}
