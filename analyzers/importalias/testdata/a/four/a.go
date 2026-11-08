// Package four allows an alias that another file justifies.
package four

import urlpkg "net/url"

// A declares the local that justifies the alias.
func A() {
	url := 1
	_ = url
	_, _ = urlpkg.Parse("x")
}
