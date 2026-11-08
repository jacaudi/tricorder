package suffix

import t "time" // want `^alias t avoids a local name; call it timepkg \(Google style: import renaming\)$`

// Rg ranges with a variable named like the package.
func Rg() {
	for time := range 3 {
		_ = time
		_ = t.Second
	}
}
