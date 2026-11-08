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
		if matches(imp.Scope(), fn, true) {
			return true
		}
	}
	return false
}

// Local reports whether fn is a method whose name and signature, receiver
// excluded, match a method of a package-level interface type declared in pkg
// itself, exported or not, so fn's signature is fixed by that interface. The
// interface's method set counts, as it does for Foreign.
func Local(pkg *types.Package, fn *types.Func) bool {
	return fn.Signature().Recv() != nil && matches(pkg.Scope(), fn, false)
}

// matches reports whether a method of an interface type declared at package
// level in sc has fn's name and signature, receiver excluded. With
// exportedOnly, an interface whose name is not exported is skipped.
func matches(sc *types.Scope, fn *types.Func, exportedOnly bool) bool {
	for _, name := range sc.Names() {
		obj, ok := sc.Lookup(name).(*types.TypeName)
		if !ok || exportedOnly && !obj.Exported() {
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
	return false
}

// Fixed reports whether fn's name and signature are fixed by an interface
// rather than chosen by fn's own package: an interface the package imports
// declares them (Foreign), or fn is a concrete method and an interface
// declared in the package does (Local). Local is not asked of an interface's
// own method, which it would always match against its own declaration, so the
// interface that declares a method is where that method's name is judged.
func Fixed(pkg *types.Package, fn *types.Func) bool {
	if Foreign(pkg, fn) {
		return true
	}
	recv := fn.Signature().Recv()
	return recv != nil && !types.IsInterface(recv.Type()) && Local(pkg, fn)
}
