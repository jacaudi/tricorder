// Package up099 shows a redundant break at the end of a switch case.
package up099

// Name names n.
func Name(n int) string {
	s := "other"
	switch n {
	case 1:
		s = "one"
		break // UP-99: redundant unlabeled break
	case 2:
		s = "two"
	}
	return s
}
