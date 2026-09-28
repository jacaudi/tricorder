// Package up077 shows an enum starting at bare iota.
package up077

// Color is a paint color.
type Color int

// Colors.
const (
	Red Color = iota // UP-77: enum starts at bare iota, not iota + 1
	Green
)

// String returns the color name.
func (c Color) String() string {
	switch c {
	case Red:
		return "red"
	case Green:
		return "green"
	default:
		return "unknown"
	}
}
