package lib

import _ `embed` // raw string path; still the embed package

//go:embed data.txt
var rawData string

// RawData returns the embedded text.
func RawData() string { return rawData }
