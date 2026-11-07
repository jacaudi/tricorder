package fixture

// NoNames reports whether names is empty; emptyslice wants len(names) == 0.
func NoNames(names []string) bool {
	return names == nil
}
