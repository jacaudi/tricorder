package suffix

import o "os" // want `^alias o avoids a local name; call it ospkg \(Google style: import renaming\)$`

// R names a result like the package.
func R() (os int) {
	_ = o.Args
	return
}
