package suffix

import i "io" // want `^alias i avoids a local name; call it iopkg \(Google style: import renaming\)$`

// Ty declares a local type named like the package.
func Ty() error {
	type io int
	var _ io
	return i.EOF
}
