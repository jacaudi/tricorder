// Package up086 shows zero values declared with composite literals.
package up086

// Point is a coordinate.
type Point struct {
	X, Y int
}

// Origin returns the zero point.
func Origin() Point {
	p := Point{} // UP-86: zero struct via empty literal
	return p
}

// Collect appends values to an empty slice.
func Collect(in []int) []int {
	out := []int{} // UP-86: empty slice literal instead of var out []int
	for _, v := range in {
		if v > 0 {
			out = append(out, v)
		}
	}
	return out
}
