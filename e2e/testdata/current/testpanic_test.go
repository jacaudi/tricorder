package fixture

import "testing"

func TestParse(t *testing.T) {
	if parse("x") != 1 {
		panic("wrong length")
	}
}
