package suffix

import (
	gt "a/dep/go-thing"
	u "a/dep/util"
	f "fmt"
)

func fmt() {}

// Both has a local name and another allowance, so the alias is not reported.
func Both() {
	thing, util := 1, 2
	_, _ = thing, util
	f.Println()
	gt.F()
	u.F()
}
