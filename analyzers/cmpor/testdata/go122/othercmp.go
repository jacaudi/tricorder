package a

import "a/gocmp"

// An import of another package named cmp takes the name.
func otherCmp(name string) string {
	if name == "" {
		name = cmp.Diff(1, 2)
	}
	if name == "" {
		name = "x"
	}
	return name
}
