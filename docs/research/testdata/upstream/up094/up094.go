// Package up094 shows the same variable assigned in both branches.
package up094

// Pick chooses a label.
func Pick(b bool) string {
	var s string
	if b {
		s = "yes"
	} else { // UP-94: both branches assign s; use a default plus a single if
		s = "no"
	}
	return s
}
