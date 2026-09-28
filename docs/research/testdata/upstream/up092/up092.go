// Package up092 shows repeated type names in composite literals, one per
// file, because gofmt reports only the first simplification of each file.
package up092

// Point is a coordinate.
type Point struct {
	X, Y int
}

// Points returns a slice of points.
func Points() []Point {
	return []Point{Point{X: 1, Y: 2}} // UP-92: repeated type in slice literal
}
