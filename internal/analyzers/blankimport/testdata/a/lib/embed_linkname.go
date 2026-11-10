package lib

import (
	_ "embed" // want `^blank import of "embed" in a library package; move it to package main or a test \(Google style: blank imports\)$`
	_ "unsafe" // for go:linkname
)

//go:linkname walltime runtime.walltime
func walltime() (sec int64, nsec int32)

// Wall returns the runtime wall clock seconds.
func Wall() int64 { s, _ := walltime(); return s }
