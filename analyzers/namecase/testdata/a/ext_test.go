package a_test

import "testing"

// External test packages are checked too.
func TestExternal(t *testing.T) {
	iosExternal := 1 // want `^iosExternal spells ios; write iOSExternal`
	_ = iosExternal
}
