// Package up092 shows repeated type names in composite literals.
package up092

// Point is a coordinate.
type Point struct {
	X, Y int
}

// Points returns a slice of points.
func Points() []Point {
	return []Point{Point{X: 1, Y: 2}} // UP-92: repeated type in slice literal
}

// Named returns a map of points.
func Named() map[string]Point {
	return map[string]Point{"a": Point{X: 1, Y: 2}} // UP-92: repeated type in map literal
}
