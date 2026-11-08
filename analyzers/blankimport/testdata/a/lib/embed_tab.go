package lib

import _ "embed" // needed by go:embed

//go:embed	data.txt
var tabbed string

// Tabbed returns the embedded text.
func Tabbed() string { return tabbed }
