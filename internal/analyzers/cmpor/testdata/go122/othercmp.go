package a

import "a/gocmp"

// An import of another package named cmp takes the name: still reported, as
// modernize does (D5).
func otherCmp(name string) string {
	if name == "" {
		name = cmp.Diff(1, 2)
	}
	if name == "" { // want `^name is set to "x" when zero; use name = cmp\.Or\(name, "x"\) \(Go 1\.22\)$`
		name = "x"
	}
	return name
}
