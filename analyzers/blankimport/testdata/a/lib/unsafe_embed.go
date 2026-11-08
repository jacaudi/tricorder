package lib

import (
	_ "embed"
	_ "unsafe" // want `^blank import of "unsafe" in a library package; move it to package main or a test \(Google style: blank imports\)$`
)

//go:embed data.txt
var unsafeData string

// UnsafeData returns the embedded text.
func UnsafeData() string { return unsafeData }
