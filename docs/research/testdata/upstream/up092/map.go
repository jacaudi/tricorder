package up092

// Named returns a map of points.
func Named() map[string]Point {
	return map[string]Point{"a": Point{X: 1, Y: 2}} // UP-92: repeated type in map literal
}
