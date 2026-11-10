package lib

import (
	_ "embed" // needed by go:embed
	_ "log/slog" // want `^blank import of "log/slog" in a library package; move it to package main or a test \(Google style: blank imports\)$`
)

//go:embed data.txt
var data string

// Data returns the embedded text.
func Data() string { return data }
