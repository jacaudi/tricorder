package a

import "testing"

func TestDefault(t *testing.T) {
	name := t.Name()
	if name == "" { // want `^name is set to "t" when zero; use name := cmp\.Or\(t\.Name\(\), "t"\) \(Go 1\.22\)$`
		name = "t"
	}
	t.Log(name)
}
