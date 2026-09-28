// Package up095 shows a variable whose scope could be reduced to an if-init.
package up095

import "strconv"

// Parse parses s.
func Parse(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	return n, nil
}

// Validate checks s parses.
func Validate(s string) error {
	_, err := strconv.Atoi(s) // UP-95: err used only by the next if; use if-init
	if err != nil {
		return err
	}
	return nil
}
