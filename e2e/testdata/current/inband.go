package fixture

import "strconv"

// ParsePort parses s, or returns -1; inband wants an error result.
func ParsePort(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return -1
	}
	return n
}
