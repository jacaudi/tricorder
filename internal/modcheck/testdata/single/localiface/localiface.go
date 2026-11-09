// Package localiface has a package-level interface and a function-local one
// of the same name.
package localiface

// Port is the package-level interface; Adapter implements it.
type Port interface{ DoLocalIface() }

// Adapter implements Port.
type Adapter struct{}

// DoLocalIface implements Port.
func (Adapter) DoLocalIface() {}

func shadow() {
	type Port interface{ DoLocalIface() }
	var _ Port
}
