package lib

import _ "embed" // want `^blank import of "embed" in a library package; move it to package main or a test \(Google style: blank imports\)$`

//go:embedded is not a directive
