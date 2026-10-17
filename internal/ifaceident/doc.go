// Package ifaceident matches a method, by name and signature, against the
// methods of the exported interfaces declared in the packages its package
// imports directly. A match means an imported interface fixes the method's
// signature; it does not decide that the method's type satisfies the
// interface.
package ifaceident
