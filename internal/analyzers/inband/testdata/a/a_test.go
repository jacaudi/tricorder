package a

import "strconv"

// _test.go files are not checked (D173).
func testPort(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return -1
	}
	return n
}
