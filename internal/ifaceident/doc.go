// Package ifaceident matches a method, by name and signature, against the
// methods of the exported interfaces declared in the packages its package
// imports directly, or of the interfaces declared in its own package. A match
// means an interface fixes the method's signature; it does not decide that
// the method's type satisfies the interface. It also yields the names the
// naming rules judge, which is the scope D213 gives them: the declared
// functions and methods, and the methods of named interface types.
package ifaceident
