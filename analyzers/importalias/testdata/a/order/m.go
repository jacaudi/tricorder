// Package order lists the other files of an alias in sorted order.
package order

import mm "a/dep/go-thing" // want `^"a/dep/go-thing" is imported as mm here and zz in (a_test\.go, )?z\.go; use one name \(Google style: import renaming\)$`

var _ = mm.F
