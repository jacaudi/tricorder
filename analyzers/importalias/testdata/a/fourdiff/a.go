// Package fourdiff has a justified alias and an unjustified other one.
package fourdiff

import urlpkg "net/url" // want `^"net/url" is imported as urlpkg here and nu in b\.go; use one name \(Google style: import renaming\)$`

// A declares the local that justifies urlpkg.
func A() {
	url := 1
	_ = url
	_, _ = urlpkg.Parse("x")
}
