package four

import xh "net/http" // want `^alias xh avoids a local name; call it httppkg \(Google style: import renaming\)$`

// C declares the local that justifies the alias.
func C() {
	http := 1
	_ = http
	_ = xh.StatusOK
}
