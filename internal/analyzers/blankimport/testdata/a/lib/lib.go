// Package lib holds blank imports in a grouped import declaration.
package lib

import (
	// Registers the PNG decoder.
	// want +4 `^blank import of "image/jpeg" in a library package;`
	// want +1 `^blank import of "image/png" in a library package; move it to package main or a test \(Google style: blank imports\)$`
	_ "image/png"
	_ "image/gif" // registers GIF // want `^blank import of "image/gif" in a library package; move it to package main or a test \(Google style: blank imports\)$`
	_ "image/jpeg"
	_ "time/tzdata" //nolint:revive // want `^blank import of "time/tzdata" in a library package; move it to package main or a test \(Google style: blank imports\)$`
	_ `expvar` // raw string path // want "^blank import of `expvar` in a library package; move it to package main or a test \\(Google style: blank imports\\)$"
	// Plain is a commented import that is not blank.
	"unicode"
	// Named is a commented import that is not blank.
	str "strings"
	_ "net/http/pprof"
)

// Upper uses the named import.
func Upper(s string) string { return str.ToUpper(s) + string(unicode.MaxRune) }
