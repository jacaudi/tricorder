// Package tests carries a doc in an in-package test file, which is not read.
package tests

import "testing"

func TestTests(t *testing.T) { Tests() }
