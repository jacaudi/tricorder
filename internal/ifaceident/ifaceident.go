package ifaceident

import "go/types"

// Foreign reports whether fn is a method whose name and signature, receiver
// excluded, match a method of an exported package-level interface type
// declared in a package pkg imports directly, so fn's signature is fixed by
// that interface rather than by fn's own package. The interface's method set
// counts, so a method of an interface it embeds matches too, wherever that
// interface is declared.
func Foreign(pkg *types.Package, fn *types.Func) bool {
	if fn.Signature().Recv() == nil {
		return false
	}
	for _, imp := range pkg.Imports() {
		sc := imp.Scope()
		for _, name := range sc.Names() {
			obj, ok := sc.Lookup(name).(*types.TypeName)
			if !ok || !obj.Exported() {
				continue
			}
			iface, ok := obj.Type().Underlying().(*types.Interface)
			if !ok {
				continue
			}
			for m := range iface.Methods() {
				// Identical ignores receivers.
				if m.Name() == fn.Name() && types.Identical(m.Type(), fn.Type()) {
					return true
				}
			}
		}
	}
	return false
}
