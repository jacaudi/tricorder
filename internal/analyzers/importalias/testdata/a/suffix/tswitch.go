package suffix

import b "bytes" // want `^alias b avoids a local name; call it bytespkg \(Google style: import renaming\)$`

// T binds a type-switch variable named like the package.
func T(x any) int {
	switch bytes := x.(type) {
	case int:
		return bytes + b.MinRead
	}
	return 0
}
