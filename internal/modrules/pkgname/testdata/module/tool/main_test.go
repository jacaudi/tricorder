package main_test

import (
	"testing"

	"example.com/pn/tool"
)

// A main package is not a library, though its external test package imports it.
func TestX(t *testing.T) {
	main := main.X
	_ = main
}
