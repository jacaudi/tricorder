// Package up016 shows shadowed predeclared identifiers.
package up016

// Measure counts items.
func Measure(items []string) int {
	len := 0 // UP-16: local var shadows builtin func len
	for range items {
		len++
	}
	return len
}

// Convert doubles n.
func Convert(new int) int { return new * 2 } // UP-16: parameter shadows builtin new

// Label returns a label.
func Label(s string) string {
	string := s + "!" // UP-16: local var shadows predeclared type string
	return string
}

func copy(s string) string { return s + s } // UP-16: package-level func shadows builtin copy

// Double repeats s.
func Double(s string) string { return copy(s) }
