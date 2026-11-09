package xt_test

import "fixture/geninst/internal/xt"

// inXTest is declared in an external test file: never reported.
func inXTest[T any]() {}

func use() {
	xt.Gen[int]()
	inXTest[int]()
}
