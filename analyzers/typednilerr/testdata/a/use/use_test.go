package use

import (
	"testing"

	"a/decl"
)

func TestConvert(t *testing.T) {
	var err error = maybe() // want `maybe\(\) has concrete type \*a/decl\.E and may be nil`
	_ = err
	take(decl.New())
}
